#include "device_windows.h"
#include <string.h>

static void release_target(GXDX11 *dx) {
    if (dx->context) {
        ID3D11ShaderResourceView *none = NULL;
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 4, 1, &none);
    }
    gx_dx11_release_post_targets(dx);
    if (dx->window_color) {
        ID3D11ShaderResourceView_Release(dx->window_color);
        dx->window_color = NULL;
    }
    dx->window_target = NULL;
    dx->scaled_depth_sample = NULL;
    if (dx->preview_depth) {
        ID3D11DepthStencilView_Release(dx->preview_depth);
        dx->preview_depth = NULL;
    }
    gx_dx11_end_preview(dx);
    if (dx->depth_sample) {
        ID3D11ShaderResourceView_Release(dx->depth_sample);
        dx->depth_sample = NULL;
    }
    if (dx->depth_texture) {
        ID3D11Texture2D_Release(dx->depth_texture);
        dx->depth_texture = NULL;
    }
    if (dx->depth) {
        ID3D11DepthStencilView_Release(dx->depth);
        dx->depth = NULL;
    }
    if (dx->target) {
        ID3D11DeviceContext_OMSetRenderTargets(dx->context, 0, NULL, NULL);
        ID3D11RenderTargetView_Release(dx->target);
        dx->target = NULL;
    }
}

static HRESULT create_target(GXDX11 *dx) {
    ID3D11Texture2D *buffer = NULL;
    HRESULT hr = IDXGISwapChain1_GetBuffer(dx->swap, 0, &IID_ID3D11Texture2D, (void **)&buffer);
    if (FAILED(hr)) return hr;
    hr = ID3D11Device_CreateRenderTargetView(dx->device, (ID3D11Resource *)buffer, NULL, &dx->target);
    if (SUCCEEDED(hr)) {
        dx->window_target = dx->target;
        // Drivers without a readable back buffer use the post-processing copy.
        ID3D11Device_CreateShaderResourceView(dx->device, (ID3D11Resource *)buffer, NULL, &dx->window_color);
    }
    ID3D11Texture2D_Release(buffer);
    if (FAILED(hr)) return hr;
    D3D11_TEXTURE2D_DESC depth_desc = {
        .Width = dx->width, .Height = dx->height, .MipLevels = 1, .ArraySize = 1,
        .Format = DXGI_FORMAT_R32_TYPELESS, .SampleDesc = {1, 0},
        .BindFlags = D3D11_BIND_DEPTH_STENCIL | D3D11_BIND_SHADER_RESOURCE,
    };
    const D3D11_DEPTH_STENCIL_VIEW_DESC writable = {
        .Format = DXGI_FORMAT_D32_FLOAT, .ViewDimension = D3D11_DSV_DIMENSION_TEXTURE2D,
    };
    const D3D11_SHADER_RESOURCE_VIEW_DESC readable = {
        .Format = DXGI_FORMAT_R32_FLOAT, .ViewDimension = D3D11_SRV_DIMENSION_TEXTURE2D,
        .Texture2D = {0, 1},
    };
    hr = ID3D11Device_CreateTexture2D(dx->device, &depth_desc, NULL, &dx->depth_texture);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateDepthStencilView(dx->device,
        (ID3D11Resource *)dx->depth_texture, &writable, &dx->depth);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateShaderResourceView(dx->device,
        (ID3D11Resource *)dx->depth_texture, &readable, &dx->depth_sample);
    if (FAILED(hr)) release_target(dx);
    return hr;
}

HRESULT gx_dx11_open(GXDX11 *dx, HWND window, UINT width, UINT height) {
    const D3D_FEATURE_LEVEL level = D3D_FEATURE_LEVEL_11_0;
    IDXGIDevice *dxgi = NULL;
    IDXGIAdapter *adapter = NULL;
    IDXGIFactory2 *factory = NULL;
    DXGI_SWAP_CHAIN_DESC1 desc = {
        .Width = width,
        .Height = height,
        .Format = DXGI_FORMAT_R8G8B8A8_UNORM,
        .SampleDesc = {1, 0},
        .BufferUsage = DXGI_USAGE_RENDER_TARGET_OUTPUT | DXGI_USAGE_SHADER_INPUT,
        .BufferCount = 2,
        .SwapEffect = DXGI_SWAP_EFFECT_FLIP_DISCARD,
        .AlphaMode = DXGI_ALPHA_MODE_IGNORE,
    };
    HRESULT hr = D3D11CreateDevice(NULL, D3D_DRIVER_TYPE_HARDWARE, NULL, 0,
        &level, 1, D3D11_SDK_VERSION, &dx->device, NULL, &dx->context);
    if (SUCCEEDED(hr)) hr = ID3D11Device_QueryInterface(dx->device, &IID_IDXGIDevice, (void **)&dxgi);
    if (SUCCEEDED(hr)) hr = IDXGIDevice_GetAdapter(dxgi, &adapter);
    if (SUCCEEDED(hr)) hr = IDXGIAdapter_GetDesc(adapter, &dx->adapter);
    if (SUCCEEDED(hr)) hr = IDXGIAdapter_GetParent(adapter, &IID_IDXGIFactory2, (void **)&factory);
    if (SUCCEEDED(hr)) {
        hr = IDXGIFactory2_CreateSwapChainForHwnd(factory, (IUnknown *)dx->device, window, &desc, NULL, NULL, &dx->swap);
        if (FAILED(hr)) {
            desc.BufferUsage = DXGI_USAGE_RENDER_TARGET_OUTPUT;
            hr = IDXGIFactory2_CreateSwapChainForHwnd(factory, (IUnknown *)dx->device, window, &desc, NULL, NULL, &dx->swap);
        }
    }
    if (SUCCEEDED(hr)) hr = IDXGIFactory2_MakeWindowAssociation(factory, window, DXGI_MWA_NO_ALT_ENTER);
    if (factory) IDXGIFactory2_Release(factory);
    if (adapter) {
        IDXGIAdapter_QueryInterface(adapter, &IID_IDXGIAdapter3, (void **)&dx->memory_adapter);
        IDXGIAdapter_Release(adapter);
    }
    if (dxgi) IDXGIDevice_Release(dxgi);
    dx->width = width;
    dx->height = height;
    if (SUCCEEDED(hr)) hr = create_target(dx);
    if (FAILED(hr)) {
        gx_dx11_close(dx);
        return hr;
    }
    return S_OK;
}

HRESULT gx_dx11_resize(GXDX11 *dx, UINT width, UINT height) {
    if (width == dx->width && height == dx->height && dx->target) return S_OK;
    release_target(dx);
    HRESULT hr = IDXGISwapChain1_ResizeBuffers(dx->swap, 0, width, height, DXGI_FORMAT_UNKNOWN, 0);
    if (FAILED(hr)) return hr;
    dx->width = width;
    dx->height = height;
    return create_target(dx);
}

HRESULT gx_dx11_clear_color(GXDX11 *dx, float r, float g, float b, float a) {
    if (!dx->target) return E_FAIL;
    const float color[] = {r, g, b, a};
    ID3D11DeviceContext_ClearRenderTargetView(dx->context, dx->target, color);
    return S_OK;
}

HRESULT gx_dx11_clear(GXDX11 *dx, float r, float g, float b, float a) {
    HRESULT hr = gx_dx11_clear_color(dx, r, g, b, a);
    if (FAILED(hr)) return hr;
    ID3D11DeviceContext_ClearDepthStencilView(dx->context, dx->depth, D3D11_CLEAR_DEPTH, dx->reverse_depth ? 0.0f : 1.0f, 0);
    return S_OK;
}

HRESULT gx_dx11_present(GXDX11 *dx, UINT interval) {
    if (!dx->target) return E_FAIL;
    return IDXGISwapChain1_Present(dx->swap, interval, 0);
}

void gx_dx11_close(GXDX11 *dx) {
    release_target(dx);
    if (dx->context) ID3D11DeviceContext_ClearState(dx->context);
    gx_dx11_release_timing(dx);
    if (dx->memory_adapter) IDXGIAdapter3_Release(dx->memory_adapter);
    if (dx->finish_query) ID3D11Query_Release(dx->finish_query);
    if (dx->opaque) ID3D11BlendState_Release(dx->opaque);
    for (UINT i = 0; i < ARRAYSIZE(dx->blend); ++i) {
        if (dx->blend[i]) ID3D11BlendState_Release(dx->blend[i]);
    }
    for (UINT i = 0; i < ARRAYSIZE(dx->effect_blend); ++i) {
        for (UINT j = 0; j < ARRAYSIZE(dx->effect_blend[i]); ++j) {
            if (dx->effect_blend[i][j]) ID3D11BlendState_Release(dx->effect_blend[i][j]);
        }
    }
    for (UINT i = 0; i < 2; ++i) {
        if (dx->read_depth[i]) ID3D11DepthStencilState_Release(dx->read_depth[i]);
        if (dx->write_depth[i]) ID3D11DepthStencilState_Release(dx->write_depth[i]);
    }
    if (dx->no_depth) ID3D11DepthStencilState_Release(dx->no_depth);
    if (dx->point_mip[0]) ID3D11SamplerState_Release(dx->point_mip[0]);
    if (dx->point_mip[1]) ID3D11SamplerState_Release(dx->point_mip[1]);
    for (UINT i = 0; i < 2; ++i) {
        if (dx->raster_project[i]) ID3D11RasterizerState_Release(dx->raster_project[i]);
    }
    if (dx->raster_cull) ID3D11RasterizerState_Release(dx->raster_cull);
    if (dx->raster) ID3D11RasterizerState_Release(dx->raster);
    if (dx->wrap_sampler) ID3D11SamplerState_Release(dx->wrap_sampler);
    if (dx->white) ID3D11ShaderResourceView_Release(dx->white);
    if (dx->sampler) ID3D11SamplerState_Release(dx->sampler);
    if (dx->depth_pixel) ID3D11Texture2D_Release(dx->depth_pixel);
    for (UINT i = 0; i < ARRAYSIZE(dx->hover_pixels); ++i) {
        if (dx->hover_pixels[i]) ID3D11Texture2D_Release(dx->hover_pixels[i]);
    }
    if (dx->sample_output) ID3D11UnorderedAccessView_Release(dx->sample_output);
    if (dx->sample_result) ID3D11Texture2D_Release(dx->sample_result);
    if (dx->sample_coordinate) ID3D11Buffer_Release(dx->sample_coordinate);
    if (dx->sample_depth) ID3D11ComputeShader_Release(dx->sample_depth);
    if (dx->crowd_palette_view) ID3D11ShaderResourceView_Release(dx->crowd_palette_view);
    if (dx->crowd_palette) ID3D11Buffer_Release(dx->crowd_palette);
    if (dx->map_placement_view) ID3D11ShaderResourceView_Release(dx->map_placement_view);
    if (dx->map_placements) ID3D11Buffer_Release(dx->map_placements);
    if (dx->instances) ID3D11Buffer_Release(dx->instances);
    if (dx->palette) ID3D11Buffer_Release(dx->palette);
    if (dx->transform) ID3D11Buffer_Release(dx->transform);
    if (dx->indices) ID3D11Buffer_Release(dx->indices);
    if (dx->vertices) ID3D11Buffer_Release(dx->vertices);
    if (dx->glow_blend) ID3D11BlendState_Release(dx->glow_blend);
    if (dx->post_constants) ID3D11Buffer_Release(dx->post_constants);
    if (dx->resolve_depth_shader) ID3D11PixelShader_Release(dx->resolve_depth_shader);
    if (dx->post_shader) ID3D11PixelShader_Release(dx->post_shader);
    if (dx->fullscreen_shader) ID3D11VertexShader_Release(dx->fullscreen_shader);
    if (dx->sprite_vertices) ID3D11Buffer_Release(dx->sprite_vertices);
    if (dx->sprite_layout) ID3D11InputLayout_Release(dx->sprite_layout);
    if (dx->sprite_vertex) ID3D11VertexShader_Release(dx->sprite_vertex);
    if (dx->static_layout) ID3D11InputLayout_Release(dx->static_layout);
    if (dx->static_vertex) ID3D11VertexShader_Release(dx->static_vertex);
    if (dx->cloth_vertex) ID3D11VertexShader_Release(dx->cloth_vertex);
    if (dx->static_terrain_vertex) ID3D11VertexShader_Release(dx->static_terrain_vertex);
    if (dx->layout) ID3D11InputLayout_Release(dx->layout);
    if (dx->terrain_overlay) ID3D11PixelShader_Release(dx->terrain_overlay);
    if (dx->terrain_base) ID3D11PixelShader_Release(dx->terrain_base);
    if (dx->map_effect_pixel) ID3D11PixelShader_Release(dx->map_effect_pixel);
    if (dx->map_skin_pixel) ID3D11PixelShader_Release(dx->map_skin_pixel);
    if (dx->map_pixel) ID3D11PixelShader_Release(dx->map_pixel);
    if (dx->map_index_view) ID3D11UnorderedAccessView_Release(dx->map_index_view);
    if (dx->map_index_output) ID3D11Buffer_Release(dx->map_index_output);
    if (dx->map_compact) ID3D11ComputeShader_Release(dx->map_compact);
    if (dx->map_effect_vertex) ID3D11VertexShader_Release(dx->map_effect_vertex);
    if (dx->map_cloth_vertex) ID3D11VertexShader_Release(dx->map_cloth_vertex);
    if (dx->map_skin_vertex) ID3D11VertexShader_Release(dx->map_skin_vertex);
    if (dx->map_vertex) ID3D11VertexShader_Release(dx->map_vertex);
    if (dx->terrain_vertex) ID3D11VertexShader_Release(dx->terrain_vertex);
    if (dx->model_shader) ID3D11PixelShader_Release(dx->model_shader);
    if (dx->pixel_shader) ID3D11PixelShader_Release(dx->pixel_shader);
    if (dx->crowd_vertex) ID3D11VertexShader_Release(dx->crowd_vertex);
    if (dx->vertex_shader) ID3D11VertexShader_Release(dx->vertex_shader);
    if (dx->swap) IDXGISwapChain1_Release(dx->swap);
    if (dx->context) ID3D11DeviceContext_Release(dx->context);
    if (dx->device) ID3D11Device_Release(dx->device);
    memset(dx, 0, sizeof(*dx));
}

HRESULT gx_dx11_read(GXDX11 *dx, void *pixels) {
    if (!dx->target) return E_FAIL;
    ID3D11Texture2D *buffer = NULL;
    HRESULT hr = IDXGISwapChain1_GetBuffer(dx->swap, 0, &IID_ID3D11Texture2D, (void **)&buffer);
    if (FAILED(hr)) return hr;
    D3D11_TEXTURE2D_DESC desc;
    ID3D11Texture2D_GetDesc(buffer, &desc);
    desc.Usage = D3D11_USAGE_STAGING;
    desc.BindFlags = 0;
    desc.CPUAccessFlags = D3D11_CPU_ACCESS_READ;
    desc.MiscFlags = 0;

    ID3D11Texture2D *staging = NULL;
    hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &staging);
    if (SUCCEEDED(hr)) {
        ID3D11DeviceContext_CopyResource(dx->context, (ID3D11Resource *)staging, (ID3D11Resource *)buffer);
        D3D11_MAPPED_SUBRESOURCE mapped;
        hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)staging, 0, D3D11_MAP_READ, 0, &mapped);
        if (SUCCEEDED(hr)) {
            size_t stride = (size_t)dx->width * 4;
            for (UINT y = 0; y < dx->height; ++y) {
                memcpy((char *)pixels + y * stride, (const char *)mapped.pData + (size_t)y * mapped.RowPitch, stride);
            }
            ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)staging, 0);
        }
        ID3D11Texture2D_Release(staging);
    }
    ID3D11Texture2D_Release(buffer);
    return hr;
}

HRESULT gx_dx11_preview(GXDX11 *dx, float x, float y, float width, float height) {
    if (!dx->target || width <= 0 || height <= 0 || dx->preview_viewport.Width > 0) return E_INVALIDARG;
    if (!dx->preview_depth) {
        const D3D11_TEXTURE2D_DESC desc = {
            .Width = dx->width, .Height = dx->height, .MipLevels = 1, .ArraySize = 1,
            .Format = DXGI_FORMAT_D32_FLOAT, .SampleDesc = {1, 0},
            .BindFlags = D3D11_BIND_DEPTH_STENCIL,
        };
        ID3D11Texture2D *texture = NULL;
        HRESULT hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &texture);
        if (FAILED(hr)) return hr;
        hr = ID3D11Device_CreateDepthStencilView(dx->device, (ID3D11Resource *)texture, NULL, &dx->preview_depth);
        ID3D11Texture2D_Release(texture);
        if (FAILED(hr)) return hr;
    }
    ID3D11DeviceContext_ClearDepthStencilView(dx->context, dx->preview_depth, D3D11_CLEAR_DEPTH, 1.0f, 0);
    dx->preview_viewport = (D3D11_VIEWPORT){x, y, width, height, 0, 1};
    return S_OK;
}

void gx_dx11_end_preview(GXDX11 *dx) {
    dx->preview_viewport.Width = 0;
}

void gx_dx11_free_target(GXDX11Target *target) {
    if (target->color) ID3D11RenderTargetView_Release(target->color);
    if (target->depth) ID3D11DepthStencilView_Release(target->depth);
    if (target->depth_sample) ID3D11ShaderResourceView_Release(target->depth_sample);
    if (target->texture) ID3D11ShaderResourceView_Release(target->texture);
    if (target->resolved_depth) ID3D11RenderTargetView_Release(target->resolved_depth);
    if (target->resolved_depth_sample) ID3D11ShaderResourceView_Release(target->resolved_depth_sample);
    memset(target, 0, sizeof(*target));
}

static HRESULT new_target(GXDX11 *dx, UINT width, UINT height, GXDX11Target *target, BOOL readable_depth, UINT samples) {
    D3D11_TEXTURE2D_DESC desc = {
        .Width = width, .Height = height, .MipLevels = 1, .ArraySize = 1,
        .Format = DXGI_FORMAT_R8G8B8A8_UNORM, .SampleDesc = {1, 0},
        .BindFlags = D3D11_BIND_RENDER_TARGET | D3D11_BIND_SHADER_RESOURCE,
    };
    ID3D11Texture2D *color = NULL, *depth = NULL;
    HRESULT hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &color);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateShaderResourceView(dx->device, (ID3D11Resource *)color, NULL, &target->texture);
    if (SUCCEEDED(hr) && samples > 1) {
        ID3D11Texture2D_Release(color);
        color = NULL;
        desc.SampleDesc.Count = samples;
        desc.BindFlags = D3D11_BIND_RENDER_TARGET;
        hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &color);
    }
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateRenderTargetView(dx->device, (ID3D11Resource *)color, NULL, &target->color);
    desc.Format = readable_depth ? DXGI_FORMAT_R32_TYPELESS : DXGI_FORMAT_D32_FLOAT;
    desc.BindFlags = D3D11_BIND_DEPTH_STENCIL | (readable_depth ? D3D11_BIND_SHADER_RESOURCE : 0);
    const D3D11_DEPTH_STENCIL_VIEW_DESC writable = {
        .Format = DXGI_FORMAT_D32_FLOAT,
        .ViewDimension = samples > 1 ? D3D11_DSV_DIMENSION_TEXTURE2DMS : D3D11_DSV_DIMENSION_TEXTURE2D,
    };
    D3D11_SHADER_RESOURCE_VIEW_DESC readable = {
        .Format = DXGI_FORMAT_R32_FLOAT, .ViewDimension = D3D11_SRV_DIMENSION_TEXTURE2D,
        .Texture2D = {0, 1},
    };
    if (samples > 1) {
        readable.ViewDimension = D3D11_SRV_DIMENSION_TEXTURE2DMS;
        readable.Texture2DMS.UnusedField_NothingToDefine = 0;
    }
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &depth);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateDepthStencilView(dx->device, (ID3D11Resource *)depth, &writable, &target->depth);
    if (SUCCEEDED(hr) && readable_depth) hr = ID3D11Device_CreateShaderResourceView(dx->device,
        (ID3D11Resource *)depth, &readable, &target->depth_sample);
    if (color) ID3D11Texture2D_Release(color);
    if (depth) ID3D11Texture2D_Release(depth);
    if (SUCCEEDED(hr) && samples > 1) {
        ID3D11Texture2D *resolved = NULL;
        desc.Format = DXGI_FORMAT_R32_FLOAT;
        desc.SampleDesc.Count = 1;
        desc.BindFlags = D3D11_BIND_RENDER_TARGET | D3D11_BIND_SHADER_RESOURCE;
        hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &resolved);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateRenderTargetView(dx->device,
            (ID3D11Resource *)resolved, NULL, &target->resolved_depth);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateShaderResourceView(dx->device,
            (ID3D11Resource *)resolved, NULL, &target->resolved_depth_sample);
        if (resolved) ID3D11Texture2D_Release(resolved);
    }
    if (FAILED(hr)) {
        gx_dx11_free_target(target);
        return hr;
    }
    target->width = width;
    target->height = height;
    target->samples = samples;
    return S_OK;
}

HRESULT gx_dx11_new_target(GXDX11 *dx, UINT width, UINT height, GXDX11Target *target) {
    return new_target(dx, width, height, target, FALSE, 1);
}

UINT gx_dx11_scene_samples(GXDX11 *dx) {
    UINT support = 0;
    if (!dx->device || FAILED(ID3D11Device_CheckFormatSupport(dx->device, DXGI_FORMAT_R32_FLOAT, &support)) ||
        !(support & D3D11_FORMAT_SUPPORT_MULTISAMPLE_LOAD)) return 1;
    for (UINT samples = 4; samples > 1; samples /= 2) {
        UINT color = 0, depth = 0;
        if (SUCCEEDED(ID3D11Device_CheckMultisampleQualityLevels(dx->device, DXGI_FORMAT_R8G8B8A8_UNORM, samples, &color)) &&
            SUCCEEDED(ID3D11Device_CheckMultisampleQualityLevels(dx->device, DXGI_FORMAT_D32_FLOAT, samples, &depth)) &&
            color && depth) return samples;
    }
    return 1;
}

HRESULT gx_dx11_new_scene_target(GXDX11 *dx, UINT width, UINT height, UINT samples, GXDX11Target *target) {
    return new_target(dx, width, height, target, TRUE, samples);
}

HRESULT gx_dx11_begin_capture(GXDX11 *dx, const GXDX11Target *target, GXDX11Capture *capture, BOOL reverse, const float *clear) {
    if (!target->color || target->color == dx->target) return E_INVALIDARG;
    capture->target = dx->target;
    capture->depth = dx->depth;
    capture->width = dx->width;
    capture->height = dx->height;
    capture->reverse_depth = dx->reverse_depth;
    dx->reverse_depth = reverse;
    dx->target = target->color;
    dx->depth = target->depth;
    dx->width = target->width;
    dx->height = target->height;

    // The previous pass can still have this target bound for sampling.
    ID3D11ShaderResourceView *empty[18] = {0};
    ID3D11DeviceContext_PSSetShaderResources(dx->context, 0, ARRAYSIZE(empty), empty);
    return gx_dx11_clear(dx, clear[0], clear[1], clear[2], clear[3]);
}

void gx_dx11_end_capture(GXDX11 *dx, const GXDX11Capture *capture) {
    ID3D11DeviceContext_OMSetRenderTargets(dx->context, 0, NULL, NULL);
    dx->target = capture->target;
    dx->depth = capture->depth;
    dx->width = capture->width;
    dx->height = capture->height;
    dx->reverse_depth = capture->reverse_depth;
}

HRESULT gx_dx11_copy_color(GXDX11 *dx, UINT x, UINT y, UINT width, UINT height, ID3D11ShaderResourceView **copy) {
    if (!dx->target || x >= dx->width || y >= dx->height ||
        width == 0 || height == 0 || width > dx->width - x || height > dx->height - y) return E_INVALIDARG;
    HRESULT hr = S_OK;
    if (!*copy) {
        const D3D11_TEXTURE2D_DESC desc = {
            .Width = dx->width, .Height = dx->height, .MipLevels = 1, .ArraySize = 1,
            .Format = DXGI_FORMAT_R8G8B8A8_UNORM, .SampleDesc = {1, 0},
            .BindFlags = D3D11_BIND_SHADER_RESOURCE,
        };
        ID3D11Texture2D *texture = NULL;
        hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &texture);
        if (SUCCEEDED(hr)) {
            hr = ID3D11Device_CreateShaderResourceView(dx->device, (ID3D11Resource *)texture, NULL, copy);
            ID3D11Texture2D_Release(texture);
        }
        if (FAILED(hr)) return hr;
    }
    ID3D11Resource *source = NULL, *destination = NULL;
    ID3D11RenderTargetView_GetResource(dx->target, &source);
    ID3D11ShaderResourceView_GetResource(*copy, &destination);
    ID3D11ShaderResourceView *empty = NULL;
    ID3D11DeviceContext_PSSetShaderResources(dx->context, 6, 1, &empty);
    ID3D11DeviceContext_OMSetRenderTargets(dx->context, 0, NULL, NULL);
    D3D11_RENDER_TARGET_VIEW_DESC view;
    ID3D11RenderTargetView_GetDesc(dx->target, &view);
    if (view.ViewDimension == D3D11_RTV_DIMENSION_TEXTURE2DMS) {
        ID3D11DeviceContext_ResolveSubresource(dx->context, destination, 0, source, 0, DXGI_FORMAT_R8G8B8A8_UNORM);
    } else {
        const D3D11_BOX box = {x, y, 0, x + width, y + height, 1};
        ID3D11DeviceContext_CopySubresourceRegion(dx->context, destination, 0, x, y, 0, source, 0, &box);
    }
    ID3D11Resource_Release(destination);
    ID3D11Resource_Release(source);
    return S_OK;
}

HRESULT gx_dx11_finish(GXDX11 *dx) {
    if (!dx->context) return E_FAIL;
    if (!dx->finish_query) {
        const D3D11_QUERY_DESC desc = {D3D11_QUERY_EVENT, 0};
        HRESULT hr = ID3D11Device_CreateQuery(dx->device, &desc, &dx->finish_query);
        if (FAILED(hr)) return hr;
    }
    ID3D11DeviceContext_End(dx->context, (ID3D11Asynchronous *)dx->finish_query);
    ID3D11DeviceContext_Flush(dx->context);
    ULONGLONG start = GetTickCount64();
    for (;;) {
        HRESULT hr = ID3D11DeviceContext_GetData(dx->context,
            (ID3D11Asynchronous *)dx->finish_query, NULL, 0, D3D11_ASYNC_GETDATA_DONOTFLUSH);
        if (hr != S_FALSE) return hr;
        if (GetTickCount64() - start >= 10000) return HRESULT_FROM_WIN32(WAIT_TIMEOUT);
        SwitchToThread();
    }
}
