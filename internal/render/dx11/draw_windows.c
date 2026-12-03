#include "device_windows.h"
#include <d3dcompiler.h>
#include <stddef.h>
#include <string.h>

#define GX_RGB_WRITE (D3D11_COLOR_WRITE_ENABLE_RED | D3D11_COLOR_WRITE_ENABLE_GREEN | D3D11_COLOR_WRITE_ENABLE_BLUE)

HRESULT gx_dx11_init_draw(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors) {
    ID3DBlob *vertex = NULL;
    const D3D11_INPUT_ELEMENT_DESC elements[] = {
        {"POSITION", 0, DXGI_FORMAT_R32G32B32A32_FLOAT, 0, offsetof(GXDX11Vertex, position), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 0, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11Vertex, uv), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"COLOR", 0, DXGI_FORMAT_R32G32B32A32_FLOAT, 0, offsetof(GXDX11Vertex, color), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 1, DXGI_FORMAT_R32_FLOAT, 0, offsetof(GXDX11Vertex, flat), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"BLENDWEIGHT", 0, DXGI_FORMAT_R32G32B32_FLOAT, 0, offsetof(GXDX11Vertex, weights), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"BLENDINDICES", 0, DXGI_FORMAT_R32G32B32_UINT, 0, offsetof(GXDX11Vertex, bones), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 2, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11Vertex, uv2), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 3, DXGI_FORMAT_R32_FLOAT, 0, offsetof(GXDX11Vertex, label_depth), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"NORMAL", 0, DXGI_FORMAT_R32G32B32_FLOAT, 0, offsetof(GXDX11Vertex, normal), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 4, DXGI_FORMAT_R32_UINT, 0, offsetof(GXDX11Vertex, texture_slot), D3D11_INPUT_PER_VERTEX_DATA, 0},
    };
    HRESULT hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, "vertex_main",
        "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
        ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->vertex_shader);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateInputLayout(dx->device, elements, ARRAYSIZE(elements),
        ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), &dx->layout);
    if (vertex) ID3D10Blob_Release(vertex);
    if (SUCCEEDED(hr)) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        vertex = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, "vertex_terrain",
            "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->terrain_vertex);
        if (vertex) ID3D10Blob_Release(vertex);
    }
    if (SUCCEEDED(hr)) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        vertex = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, "vertex_crowd",
            "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->crowd_vertex);
        if (vertex) ID3D10Blob_Release(vertex);
    }
    if (SUCCEEDED(hr)) {
        const D3D11_INPUT_ELEMENT_DESC sprite_elements[] = {
            {"POSITION", 0, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11ScreenVertex, position), D3D11_INPUT_PER_VERTEX_DATA, 0},
            {"TEXCOORD", 0, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11ScreenVertex, uv), D3D11_INPUT_PER_VERTEX_DATA, 0},
            {"COLOR", 0, DXGI_FORMAT_R32G32B32A32_FLOAT, 0, offsetof(GXDX11ScreenVertex, color), D3D11_INPUT_PER_VERTEX_DATA, 0},
            {"TEXCOORD", 3, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11ScreenVertex, label), D3D11_INPUT_PER_VERTEX_DATA, 0},
            {"TEXCOORD", 4, DXGI_FORMAT_R32_UINT, 0, offsetof(GXDX11ScreenVertex, texture_slot), D3D11_INPUT_PER_VERTEX_DATA, 0},
        };
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        vertex = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, "vertex_sprite",
            "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->sprite_vertex);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateInputLayout(dx->device, sprite_elements, ARRAYSIZE(sprite_elements),
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), &dx->sprite_layout);
        if (vertex) ID3D10Blob_Release(vertex);
    }
    const struct {
        const char *entry;
        ID3D11VertexShader **output;
    } packed_variants[] = {
        {"vertex_map", &dx->map_vertex},
        {"vertex_map_effect", &dx->map_effect_vertex},
        {"vertex_map_skin", &dx->map_skin_vertex},
        {"vertex_map_cloth", &dx->map_cloth_vertex},
    };
    for (UINT i = 0; i < ARRAYSIZE(packed_variants) && SUCCEEDED(hr); ++i) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        vertex = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, packed_variants[i].entry,
            "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, packed_variants[i].output);
        if (vertex) ID3D10Blob_Release(vertex);
    }
    const D3D11_INPUT_ELEMENT_DESC static_elements[] = {
        {"POSITION", 0, DXGI_FORMAT_R32G32B32_FLOAT, 0, offsetof(GXDX11StaticVertex, position), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"NORMAL", 0, DXGI_FORMAT_R32G32B32_FLOAT, 0, offsetof(GXDX11StaticVertex, normal), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 0, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11StaticVertex, uv), D3D11_INPUT_PER_VERTEX_DATA, 0},
        {"TEXCOORD", 2, DXGI_FORMAT_R32G32_FLOAT, 0, offsetof(GXDX11StaticVertex, uv2), D3D11_INPUT_PER_VERTEX_DATA, 0},
    };
    const struct {
        const char *entry;
        ID3D11VertexShader **output;
    } static_variants[] = {
        {"vertex_static", &dx->static_vertex},
        {"vertex_static_terrain", &dx->static_terrain_vertex},
        {"vertex_cloth", &dx->cloth_vertex},
    };
    for (UINT i = 0; i < ARRAYSIZE(static_variants) && SUCCEEDED(hr); ++i) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        vertex = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, static_variants[i].entry,
            "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, static_variants[i].output);
        if (SUCCEEDED(hr) && i == 0) hr = ID3D11Device_CreateInputLayout(dx->device, static_elements, ARRAYSIZE(static_elements),
            ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), &dx->static_layout);
        if (vertex) ID3D10Blob_Release(vertex);
    }
    if (SUCCEEDED(hr) && gx_dx11_can_compact_map()) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        ID3DBlob *compute = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, "compact_map",
            "cs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &compute, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateComputeShader(dx->device,
            ID3D10Blob_GetBufferPointer(compute), ID3D10Blob_GetBufferSize(compute), NULL, &dx->map_compact);
        if (compute) ID3D10Blob_Release(compute);
    }
    const struct {
        const char *entry;
        ID3D11PixelShader **output;
    } variants[] = {
        {"pixel_main", &dx->pixel_shader},
        {"pixel_model", &dx->model_shader},
        {"pixel_map", &dx->map_pixel},
        {"pixel_map_effect", &dx->map_effect_pixel},
        {"pixel_map_skin", &dx->map_skin_pixel},
        {"pixel_terrain_base", &dx->terrain_base},
        {"pixel_terrain_overlay", &dx->terrain_overlay},
    };
    for (UINT i = 0; SUCCEEDED(hr) && i < ARRAYSIZE(variants); ++i) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        ID3DBlob *pixel = NULL;
        hr = D3DCompile(shader, length, "gx_draw.hlsl", NULL, NULL, variants[i].entry,
            "ps_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &pixel, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreatePixelShader(dx->device,
            ID3D10Blob_GetBufferPointer(pixel), ID3D10Blob_GetBufferSize(pixel), NULL, variants[i].output);
        if (pixel) ID3D10Blob_Release(pixel);
    }

    D3D11_SAMPLER_DESC sampler = {
        .Filter = D3D11_FILTER_MIN_MAG_MIP_LINEAR,
        .AddressU = D3D11_TEXTURE_ADDRESS_CLAMP,
        .AddressV = D3D11_TEXTURE_ADDRESS_CLAMP,
        .AddressW = D3D11_TEXTURE_ADDRESS_CLAMP,
        .MaxAnisotropy = 1,
        .ComparisonFunc = D3D11_COMPARISON_NEVER,
        .MaxLOD = D3D11_FLOAT32_MAX,
    };
    D3D11_RASTERIZER_DESC raster = {
        .FillMode = D3D11_FILL_SOLID, .CullMode = D3D11_CULL_NONE, .DepthClipEnable = TRUE, .MultisampleEnable = TRUE,
    };
    D3D11_DEPTH_STENCIL_DESC depth_state = {
        .DepthEnable = FALSE, .DepthWriteMask = D3D11_DEPTH_WRITE_MASK_ZERO,
        .DepthFunc = D3D11_COMPARISON_ALWAYS,
    };
    D3D11_BLEND_DESC blend = {.RenderTarget = {{
        .BlendEnable = TRUE,
        .SrcBlend = D3D11_BLEND_SRC_ALPHA, .DestBlend = D3D11_BLEND_INV_SRC_ALPHA, .BlendOp = D3D11_BLEND_OP_ADD,
        .SrcBlendAlpha = D3D11_BLEND_ONE, .DestBlendAlpha = D3D11_BLEND_INV_SRC_ALPHA, .BlendOpAlpha = D3D11_BLEND_OP_ADD,
        .RenderTargetWriteMask = GX_RGB_WRITE,
    }}};
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateSamplerState(dx->device, &sampler, &dx->sampler);
    sampler.Filter = D3D11_FILTER_MIN_MAG_LINEAR_MIP_POINT;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateSamplerState(dx->device, &sampler, &dx->point_mip[0]);
    sampler.AddressU = sampler.AddressV = sampler.AddressW = D3D11_TEXTURE_ADDRESS_WRAP;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateSamplerState(dx->device, &sampler, &dx->point_mip[1]);
    sampler.Filter = D3D11_FILTER_MIN_MAG_MIP_LINEAR;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateSamplerState(dx->device, &sampler, &dx->wrap_sampler);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateRasterizerState(dx->device, &raster, &dx->raster);
    raster.CullMode = D3D11_CULL_BACK;
    raster.FrontCounterClockwise = FALSE;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateRasterizerState(dx->device, &raster, &dx->raster_cull);
    raster.CullMode = D3D11_CULL_NONE;
    for (UINT i = 0; i < 2 && SUCCEEDED(hr); ++i) {
        raster.DepthBias = i ? 1 : -1;
        raster.SlopeScaledDepthBias = i ? 1.0f : -1.0f;
        hr = ID3D11Device_CreateRasterizerState(dx->device, &raster, &dx->raster_project[i]);
    }
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateDepthStencilState(dx->device, &depth_state, &dx->no_depth);
    depth_state.DepthEnable = TRUE;
    for (UINT i = 0; i < 2 && SUCCEEDED(hr); ++i) {
        depth_state.DepthFunc = i ? D3D11_COMPARISON_GREATER_EQUAL : D3D11_COMPARISON_LESS_EQUAL;
        depth_state.DepthWriteMask = D3D11_DEPTH_WRITE_MASK_ZERO;
        hr = ID3D11Device_CreateDepthStencilState(dx->device, &depth_state, &dx->read_depth[i]);
        depth_state.DepthWriteMask = D3D11_DEPTH_WRITE_MASK_ALL;
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateDepthStencilState(dx->device, &depth_state, &dx->write_depth[i]);
    }
    // Scene/UI targets are opaque; texture alpha drives blending but must not
    // replace the target alpha used by screenshots and later blend passes.
    const D3D11_BLEND_DESC opaque = {.RenderTarget = {{.RenderTargetWriteMask = GX_RGB_WRITE}}};
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBlendState(dx->device, &opaque, &dx->opaque);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBlendState(dx->device, &blend, &dx->blend[0]);
    blend.RenderTarget[0].SrcBlend = D3D11_BLEND_ONE;
    blend.RenderTarget[0].DestBlend = D3D11_BLEND_ONE;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBlendState(dx->device, &blend, &dx->blend[1]);
    blend.RenderTarget[0].SrcBlend = D3D11_BLEND_SRC_ALPHA;
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBlendState(dx->device, &blend, &dx->blend[2]);
    const D3D11_BUFFER_DESC constants = {.ByteWidth = sizeof(GXDX11DrawConstants), .BindFlags = D3D11_BIND_CONSTANT_BUFFER};
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &constants, NULL, &dx->transform);
    const D3D11_BUFFER_DESC palette = {.ByteWidth = 256 * 16 * sizeof(float), .BindFlags = D3D11_BIND_CONSTANT_BUFFER};
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &palette, NULL, &dx->palette);
    const D3D11_BUFFER_DESC instance_buffer = {
        .ByteWidth = GX_DX11_MAX_INSTANCES * sizeof(GXDX11Instance), .Usage = D3D11_USAGE_DYNAMIC,
        .BindFlags = D3D11_BIND_CONSTANT_BUFFER, .CPUAccessFlags = D3D11_CPU_ACCESS_WRITE,
    };
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &instance_buffer, NULL, &dx->instances);
    if (SUCCEEDED(hr) && dx->map_compact) {
        const D3D11_BUFFER_DESC placements = {
            .ByteWidth = GX_DX11_MAX_MAP_PLACEMENTS * sizeof(GXDX11Instance),
            .Usage = D3D11_USAGE_DYNAMIC, .BindFlags = D3D11_BIND_SHADER_RESOURCE,
            .CPUAccessFlags = D3D11_CPU_ACCESS_WRITE,
        };
        const D3D11_SHADER_RESOURCE_VIEW_DESC view = {
            .Format = DXGI_FORMAT_R32G32B32A32_UINT, .ViewDimension = D3D11_SRV_DIMENSION_BUFFER,
            .Buffer = {.FirstElement = 0, .NumElements = GX_DX11_MAX_MAP_PLACEMENTS * sizeof(GXDX11Instance) / 16},
        };
        hr = ID3D11Device_CreateBuffer(dx->device, &placements, NULL, &dx->map_placements);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateShaderResourceView(dx->device,
            (ID3D11Resource *)dx->map_placements, &view, &dx->map_placement_view);
    }
    const UINT white = 0xffffffff;
    const D3D11_SUBRESOURCE_DATA white_source = {.pSysMem = &white, .SysMemPitch = sizeof(white)};
    if (SUCCEEDED(hr)) hr = gx_dx11_texture(dx, 1, 1, DXGI_FORMAT_R8G8B8A8_UNORM, 1, &white_source, &dx->white);
    return hr;
}

HRESULT gx_dx11_texture(GXDX11 *dx, UINT width, UINT height, DXGI_FORMAT format, UINT levels,
    const D3D11_SUBRESOURCE_DATA *source, ID3D11ShaderResourceView **view) {
    const D3D11_TEXTURE2D_DESC desc = {
        .Width = width, .Height = height, .MipLevels = levels, .ArraySize = 1,
        .Format = format, .SampleDesc = {1, 0},
        .Usage = D3D11_USAGE_IMMUTABLE, .BindFlags = D3D11_BIND_SHADER_RESOURCE,
    };
    ID3D11Texture2D *texture = NULL;
    HRESULT hr = ID3D11Device_CreateTexture2D(dx->device, &desc, source, &texture);
    if (FAILED(hr)) return hr;
    hr = ID3D11Device_CreateShaderResourceView(dx->device, (ID3D11Resource *)texture, NULL, view);
    ID3D11Texture2D_Release(texture);
    return hr;
}

static void bind_draw(GXDX11 *dx, ID3D11Buffer *vertices, BOOL static_geometry, ID3D11ShaderResourceView *texture, ID3D11ShaderResourceView *mask, ID3D11ShaderResourceView *light, ID3D11ShaderResourceView *blocks, BOOL depth, int blend, BOOL repeat, const GXDX11DrawConstants *constants, ID3D11BlendState *custom_blend, BOOL cull_back, BOOL point_mip, ID3D11PixelShader *pixel) {
    ID3D11DeviceContext *ctx = dx->context;
    const BOOL sprite = constants->screen_size[0] > 0;
    const UINT stride = sprite ? sizeof(GXDX11ScreenVertex) : (static_geometry ? sizeof(GXDX11StaticVertex) : sizeof(GXDX11Vertex)), offset = 0;
    const D3D11_VIEWPORT viewport = {0, 0, (float)dx->width, (float)dx->height, 0, 1};
    BOOL preview = dx->preview_viewport.Width > 0;
    ID3D11DepthStencilView *depth_view = preview ? dx->preview_depth : dx->depth;
    ID3D11DeviceContext_IASetInputLayout(ctx, constants->map_batch ? NULL : (sprite ? dx->sprite_layout : (static_geometry ? dx->static_layout : dx->layout)));
    ID3D11DeviceContext_IASetVertexBuffers(ctx, 0, 1, &vertices, &stride, &offset);
    ID3D11DeviceContext_IASetPrimitiveTopology(ctx, D3D11_PRIMITIVE_TOPOLOGY_TRIANGLELIST);
    ID3D11DeviceContext_UpdateSubresource(ctx, (ID3D11Resource *)dx->transform, 0, NULL, constants, 0, 0);
    ID3D11DeviceContext_VSSetConstantBuffers(ctx, 0, 1, &dx->transform);
    ID3D11DeviceContext_VSSetConstantBuffers(ctx, 1, 1, &dx->palette);
    ID3D11DeviceContext_PSSetConstantBuffers(ctx, 0, 1, &dx->transform);
    BOOL terrain = pixel == dx->terrain_base || pixel == dx->terrain_overlay;
    ID3D11VertexShader *vertex_shader = terrain ? dx->terrain_vertex : dx->vertex_shader;
    if (static_geometry) vertex_shader = terrain ? dx->static_terrain_vertex : dx->static_vertex;
    if (constants->crowd_skin == 1) vertex_shader = dx->crowd_vertex;
    if (constants->crowd_skin == 2) vertex_shader = dx->cloth_vertex;
    if (sprite) vertex_shader = dx->sprite_vertex;
    if (constants->map_batch) {
        vertex_shader = dx->map_vertex;
        if (constants->packed_crowd_mode == 1) vertex_shader = dx->map_effect_vertex;
        if (constants->packed_crowd_mode == 2) vertex_shader = dx->map_skin_vertex;
        if (constants->packed_crowd_mode == 3) vertex_shader = dx->map_cloth_vertex;
    }
    ID3D11DeviceContext_VSSetShader(ctx, vertex_shader, NULL, 0);
    ID3D11DeviceContext_PSSetShader(ctx, pixel, NULL, 0);
    ID3D11ShaderResourceView *resources[] = {texture ? texture : dx->white, mask, light, blocks, NULL, NULL, NULL, NULL, NULL};
    ID3D11DeviceContext_PSSetShaderResources(ctx, 0, ARRAYSIZE(resources), resources);
    ID3D11SamplerState *diffuse_sampler = repeat ? dx->wrap_sampler : dx->sampler;
    if (point_mip) diffuse_sampler = dx->point_mip[repeat ? 1 : 0];
    ID3D11SamplerState *samplers[] = {diffuse_sampler, dx->sampler};
    ID3D11DeviceContext_PSSetSamplers(ctx, 0, ARRAYSIZE(samplers), samplers);
    ID3D11RasterizerState *raster = cull_back ? dx->raster_cull : dx->raster;
    if (constants->shadow_mode == 2) raster = dx->raster_project[constants->reverse_depth != 0];
    ID3D11DeviceContext_RSSetState(ctx, raster);
    ID3D11DeviceContext_RSSetViewports(ctx, 1, preview ? &dx->preview_viewport : &viewport);
    ID3D11DeviceContext_OMSetRenderTargets(ctx, 1, &dx->target, depth ? depth_view : NULL);
    if (constants->name_depth && !depth) {
        ID3D11ShaderResourceView *world_depth = dx->scaled_depth_sample ? dx->scaled_depth_sample : dx->depth_sample;
        ID3D11DeviceContext_PSSetShaderResources(ctx, 4, 1, &world_depth);
    }
    ID3D11DepthStencilState *depth_state = dx->no_depth;
    if (depth) {
        UINT reversed = constants->reverse_depth != 0;
        depth_state = (blend >= 0 || custom_blend) ? dx->read_depth[reversed] : dx->write_depth[reversed];
    }
    ID3D11DeviceContext_OMSetDepthStencilState(ctx, depth_state, 0);
    ID3D11DeviceContext_OMSetBlendState(ctx, custom_blend ? custom_blend : (blend >= 0 ? dx->blend[blend] : dx->opaque), NULL, UINT_MAX);
}

static HRESULT stream_buffer(GXDX11 *dx, UINT binding, const void *data, UINT count, UINT stride,
    ID3D11Buffer **buffer, UINT *capacity) {
    if (!dx->target || !dx->vertex_shader) return E_FAIL;
    if (count > *capacity) {
        UINT next = *capacity ? *capacity : 1024;
        while (count > next) next *= 2;
        const D3D11_BUFFER_DESC desc = {
            .ByteWidth = next * stride, .Usage = D3D11_USAGE_DYNAMIC,
            .BindFlags = binding, .CPUAccessFlags = D3D11_CPU_ACCESS_WRITE,
        };
        ID3D11Buffer *replacement = NULL;
        HRESULT hr = ID3D11Device_CreateBuffer(dx->device, &desc, NULL, &replacement);
        if (FAILED(hr)) return hr;
        if (*buffer) ID3D11Buffer_Release(*buffer);
        *buffer = replacement;
        *capacity = next;
    }
    D3D11_MAPPED_SUBRESOURCE mapped;
    HRESULT hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)*buffer, 0, D3D11_MAP_WRITE_DISCARD, 0, &mapped);
    if (FAILED(hr)) return hr;
    memcpy(mapped.pData, data, (size_t)count * stride);
    ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)*buffer, 0);
    return S_OK;
}

static HRESULT stream_vertices(GXDX11 *dx, const GXDX11Vertex *vertices, UINT count) {
    return stream_buffer(dx, D3D11_BIND_VERTEX_BUFFER, vertices, count, sizeof(*vertices),
        &dx->vertices, &dx->vertex_capacity);
}

HRESULT gx_dx11_stream_mesh(GXDX11 *dx, const GXDX11Vertex *vertices, UINT vertex_count,
    const UINT *indices, UINT index_count) {
    HRESULT hr = stream_vertices(dx, vertices, vertex_count);
    if (FAILED(hr)) return hr;
    return gx_dx11_stream_indices(dx, indices, index_count);
}

HRESULT gx_dx11_stream_indices(GXDX11 *dx, const UINT *indices, UINT count) {
    return stream_buffer(dx, D3D11_BIND_INDEX_BUFFER, indices, count, sizeof(*indices), &dx->indices, &dx->index_capacity);
}

HRESULT gx_dx11_draw(GXDX11 *dx, const GXDX11Vertex *vertices, UINT count,
    ID3D11ShaderResourceView *texture, BOOL depth) {
    HRESULT hr = stream_vertices(dx, vertices, count);
    if (FAILED(hr)) return hr;
    const GXDX11DrawConstants constants = {
        .transform = {1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
        .tint = {1, 1, 1, 1},
    };
    bind_draw(dx, dx->vertices, FALSE, texture, NULL, NULL, NULL, depth, depth ? -1 : 0, FALSE, &constants, NULL, FALSE, FALSE, dx->pixel_shader);
    ID3D11DeviceContext_Draw(dx->context, count, 0);
    return S_OK;
}

static HRESULT immutable_buffer(GXDX11 *dx, UINT bytes, UINT binding, const void *data, ID3D11Buffer **buffer) {
    const D3D11_BUFFER_DESC desc = {
        .ByteWidth = bytes, .Usage = D3D11_USAGE_IMMUTABLE, .BindFlags = binding,
    };
    const D3D11_SUBRESOURCE_DATA source = {.pSysMem = data};
    return ID3D11Device_CreateBuffer(dx->device, &desc, &source, buffer);
}

HRESULT gx_dx11_map_atlas(GXDX11 *dx, const float *vertices, UINT first, UINT count, UINT capacity,
    ID3D11ShaderResourceView **view) {
    const UINT stride = 8 * sizeof(float);
    ID3D11Resource *buffer = NULL;
    if (!capacity) {
        ID3D11ShaderResourceView_GetResource(*view, &buffer);
    } else {
        const D3D11_BUFFER_DESC storage = {
            .ByteWidth = capacity * stride, .Usage = D3D11_USAGE_DEFAULT,
            .BindFlags = D3D11_BIND_SHADER_RESOURCE,
        };
        ID3D11Buffer *replacement = NULL;
        HRESULT hr = ID3D11Device_CreateBuffer(dx->device, &storage, NULL, &replacement);
        if (FAILED(hr)) return hr;
        buffer = (ID3D11Resource *)replacement;
        const D3D11_SHADER_RESOURCE_VIEW_DESC desc = {
            .Format = DXGI_FORMAT_R32G32B32A32_FLOAT, .ViewDimension = D3D11_SRV_DIMENSION_BUFFER,
            .Buffer = {.FirstElement = 0, .NumElements = capacity * 2},
        };
        ID3D11ShaderResourceView *next = NULL;
        hr = ID3D11Device_CreateShaderResourceView(dx->device, buffer, &desc, &next);
        if (FAILED(hr)) {
            ID3D11Resource_Release(buffer);
            return hr;
        }
        if (*view) {
            ID3D11Resource *previous = NULL;
            ID3D11ShaderResourceView_GetResource(*view, &previous);
            const D3D11_BOX old = {0, 0, 0, first * stride, 1, 1};
            ID3D11DeviceContext_CopySubresourceRegion(dx->context, buffer, 0, 0, 0, 0, previous, 0, &old);
            ID3D11Resource_Release(previous);
            ID3D11ShaderResourceView_Release(*view);
        }
        *view = next;
    }
    const D3D11_BOX append = {first * stride, 0, 0, (first + count) * stride, 1, 1};
    ID3D11DeviceContext_UpdateSubresource(dx->context, buffer, 0, &append, vertices, 0, 0);
    ID3D11Resource_Release(buffer);
    return S_OK;
}

HRESULT gx_dx11_mesh(GXDX11 *dx, const void *vertices, UINT vertex_count, UINT stride,
    const UINT *indices, UINT index_count, ID3D11Buffer **vertex, ID3D11Buffer **index) {
    HRESULT hr = immutable_buffer(dx, vertex_count * stride, D3D11_BIND_VERTEX_BUFFER, vertices, vertex);
    if (FAILED(hr)) return hr;
    hr = immutable_buffer(dx, index_count * sizeof(*indices), D3D11_BIND_INDEX_BUFFER, indices, index);
    if (FAILED(hr)) {
        ID3D11Buffer_Release(*vertex);
        *vertex = NULL;
    }
    return hr;
}

HRESULT gx_dx11_crowd_data(GXDX11 *dx, const float *data, UINT count) {
    if (!dx->context || !count || count > 1048576) return E_INVALIDARG;
    if (count > dx->crowd_palette_capacity) {
        UINT capacity = dx->crowd_palette_capacity ? dx->crowd_palette_capacity : 1024;
        while (capacity < count) capacity *= 2;
        const D3D11_BUFFER_DESC desc = {
            .ByteWidth = capacity * 4 * sizeof(float), .Usage = D3D11_USAGE_DYNAMIC,
            .BindFlags = D3D11_BIND_SHADER_RESOURCE, .CPUAccessFlags = D3D11_CPU_ACCESS_WRITE,
        };
        ID3D11Buffer *buffer = NULL;
        HRESULT hr = ID3D11Device_CreateBuffer(dx->device, &desc, NULL, &buffer);
        if (FAILED(hr)) return hr;
        const D3D11_SHADER_RESOURCE_VIEW_DESC view_desc = {
            .Format = DXGI_FORMAT_R32G32B32A32_FLOAT, .ViewDimension = D3D11_SRV_DIMENSION_BUFFER,
            .Buffer = {.FirstElement = 0, .NumElements = capacity},
        };
        ID3D11ShaderResourceView *view = NULL;
        hr = ID3D11Device_CreateShaderResourceView(dx->device, (ID3D11Resource *)buffer, &view_desc, &view);
        if (FAILED(hr)) {
            ID3D11Buffer_Release(buffer);
            return hr;
        }
        if (dx->crowd_palette_view) ID3D11ShaderResourceView_Release(dx->crowd_palette_view);
        if (dx->crowd_palette) ID3D11Buffer_Release(dx->crowd_palette);
        dx->crowd_palette_capacity = capacity;
        dx->crowd_palette = buffer;
        dx->crowd_palette_view = view;
    }
    D3D11_MAPPED_SUBRESOURCE mapped;
    HRESULT hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)dx->crowd_palette, 0, D3D11_MAP_WRITE_DISCARD, 0, &mapped);
    if (FAILED(hr)) return hr;
    memcpy(mapped.pData, data, (size_t)count * 4 * sizeof(float));
    ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)dx->crowd_palette, 0);
    return S_OK;
}

HRESULT gx_dx11_palette(GXDX11 *dx, const void *matrices) {
    if (!dx->palette) return E_FAIL;
    ID3D11DeviceContext_UpdateSubresource(dx->context, (ID3D11Resource *)dx->palette, 0, NULL, matrices, 0, 0);
    return S_OK;
}

static D3D11_BLEND alpha_factor(D3D11_BLEND factor) {
    switch (factor) {
    case D3D11_BLEND_SRC_COLOR: return D3D11_BLEND_SRC_ALPHA;
    case D3D11_BLEND_INV_SRC_COLOR: return D3D11_BLEND_INV_SRC_ALPHA;
    case D3D11_BLEND_DEST_COLOR: return D3D11_BLEND_DEST_ALPHA;
    case D3D11_BLEND_INV_DEST_COLOR: return D3D11_BLEND_INV_DEST_ALPHA;
    case D3D11_BLEND_SRC_ALPHA_SAT: return D3D11_BLEND_ONE;
    default: return factor;
    }
}

static HRESULT effect_blend(GXDX11 *dx, int source, int destination, ID3D11BlendState **out) {
    const D3D11_BLEND factors[] = {
        D3D11_BLEND_ZERO, D3D11_BLEND_ONE, D3D11_BLEND_SRC_COLOR, D3D11_BLEND_INV_SRC_COLOR,
        D3D11_BLEND_SRC_ALPHA, D3D11_BLEND_INV_SRC_ALPHA, D3D11_BLEND_DEST_ALPHA,
        D3D11_BLEND_INV_DEST_ALPHA, D3D11_BLEND_DEST_COLOR, D3D11_BLEND_INV_DEST_COLOR,
        D3D11_BLEND_SRC_ALPHA_SAT,
    };
    if (source < 0 || destination < 0 || source >= (int)ARRAYSIZE(factors) || destination >= 10) return E_INVALIDARG;
    ID3D11BlendState **cached = &dx->effect_blend[source][destination];
    if (!*cached) {
        const D3D11_BLEND_DESC desc = {.RenderTarget = {{
            .BlendEnable = TRUE,
            .SrcBlend = factors[source], .DestBlend = factors[destination], .BlendOp = D3D11_BLEND_OP_ADD,
            .SrcBlendAlpha = alpha_factor(factors[source]), .DestBlendAlpha = alpha_factor(factors[destination]),
            .BlendOpAlpha = D3D11_BLEND_OP_ADD, .RenderTargetWriteMask = GX_RGB_WRITE,
        }}};
        HRESULT hr = ID3D11Device_CreateBlendState(dx->device, &desc, cached);
        if (FAILED(hr)) return hr;
    }
    *out = *cached;
    return S_OK;
}

BOOL gx_dx11_can_compact_map(void) {
    const IMAGE_DOS_HEADER *header = (const IMAGE_DOS_HEADER *)GetModuleHandleW(L"d3d11.dll");
    if (!header || header->e_magic != IMAGE_DOS_SIGNATURE) return FALSE;
    // Wine can report the app-local DLL path while actually loading its
    // built-in D3D11. The loaded image's DOS stub identifies that build.
    static const char builtin[] = "Wine builtin DLL";
    if (header->e_lfanew >= (LONG)(sizeof(*header) + sizeof(builtin)) &&
        memcmp(header + 1, builtin, sizeof(builtin)) == 0) return FALSE;
    return TRUE;
}

static HRESULT compact_map_indices(GXDX11 *dx, ID3D11ShaderResourceView *atlas, UINT count,
    UINT max_indices, UINT placements, BOOL extended) {
    if (count > dx->map_index_capacity) {
        UINT capacity = dx->map_index_capacity ? dx->map_index_capacity : 65536;
        while (capacity < count) capacity *= 2;
        const D3D11_BUFFER_DESC storage = {
            .ByteWidth = capacity * sizeof(UINT), .Usage = D3D11_USAGE_DEFAULT,
            .BindFlags = D3D11_BIND_UNORDERED_ACCESS | D3D11_BIND_INDEX_BUFFER,
        };
        ID3D11Buffer *buffer = NULL;
        HRESULT hr = ID3D11Device_CreateBuffer(dx->device, &storage, NULL, &buffer);
        if (FAILED(hr)) return hr;
        const D3D11_UNORDERED_ACCESS_VIEW_DESC desc = {
            .Format = DXGI_FORMAT_R32_UINT, .ViewDimension = D3D11_UAV_DIMENSION_BUFFER,
            .Buffer = {.FirstElement = 0, .NumElements = capacity},
        };
        ID3D11UnorderedAccessView *view = NULL;
        hr = ID3D11Device_CreateUnorderedAccessView(dx->device, (ID3D11Resource *)buffer, &desc, &view);
        if (FAILED(hr)) {
            ID3D11Buffer_Release(buffer);
            return hr;
        }
        if (dx->map_index_view) ID3D11UnorderedAccessView_Release(dx->map_index_view);
        if (dx->map_index_output) ID3D11Buffer_Release(dx->map_index_output);
        dx->map_index_output = buffer;
        dx->map_index_view = view;
        dx->map_index_capacity = capacity;
    }
    ID3D11DeviceContext *ctx = dx->context;
    ID3D11DeviceContext_CSSetShader(ctx, dx->map_compact, NULL, 0);
    ID3D11DeviceContext_CSSetConstantBuffers(ctx, 0, 1, &dx->transform);
    if (extended) ID3D11DeviceContext_CSSetShaderResources(ctx, 17, 1, &dx->map_placement_view);
    else ID3D11DeviceContext_CSSetConstantBuffers(ctx, 2, 1, &dx->instances);
    ID3D11DeviceContext_CSSetShaderResources(ctx, 18, 1, &atlas);
    ID3D11DeviceContext_CSSetUnorderedAccessViews(ctx, 0, 1, &dx->map_index_view, NULL);
    ID3D11DeviceContext_Dispatch(ctx, (max_indices + 63) / 64, placements, 1);
    ID3D11UnorderedAccessView *no_output = NULL;
    ID3D11ShaderResourceView *no_input = NULL;
    ID3D11DeviceContext_CSSetUnorderedAccessViews(ctx, 0, 1, &no_output, NULL);
    if (extended) ID3D11DeviceContext_CSSetShaderResources(ctx, 17, 1, &no_input);
    ID3D11DeviceContext_CSSetShaderResources(ctx, 18, 1, &no_input);
    ID3D11DeviceContext_IASetIndexBuffer(ctx, dx->map_index_output, DXGI_FORMAT_R32_UINT, 0);
    return S_OK;
}

HRESULT gx_dx11_draw_mesh(GXDX11 *dx, ID3D11Buffer *vertex, ID3D11Buffer *index,
    UINT count, BOOL static_geometry, ID3D11ShaderResourceView *texture, ID3D11ShaderResourceView *light, const GXDX11Water *water,
    const GXDX11DrawConstants *constants, int blend, BOOL repeat, BOOL no_depth, int source, int destination, BOOL cull_back, BOOL point_mip, const GXDX11Instance *instances, UINT instance_count, ID3D11ShaderResourceView *const *slots, UINT slot_count, ID3D11ShaderResourceView *atlas) {
    if (!dx->target || !dx->vertex_shader) return E_FAIL;
    ID3D11BlendState *custom_blend = NULL;
    if (source >= 0) {
        HRESULT hr = effect_blend(dx, source, destination, &custom_blend);
        if (FAILED(hr)) return hr;
    }
    ID3D11PixelShader *pixel = constants->map_batch ? dx->map_pixel :
        (constants->shadow_mode || constants->water_reflect > 0.0f ? dx->pixel_shader : dx->model_shader);
    if (constants->packed_crowd_mode == 1) pixel = dx->map_effect_pixel;
    if (constants->packed_crowd_mode >= 2) pixel = dx->map_skin_pixel;
    bind_draw(dx, vertex, static_geometry, texture, NULL, light, NULL, !no_depth, blend, repeat, constants, custom_blend, cull_back, point_mip, pixel);
    if (slot_count) ID3D11DeviceContext_PSSetShaderResources(dx->context, 32, slot_count, slots);
    if (water && water->reflection) {
        ID3D11ShaderResourceView *views[] = {water->reflection, water->background, water->normal_a, water->normal_b};
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 5, ARRAYSIZE(views), views);
    }
    ID3D11DeviceContext_IASetIndexBuffer(dx->context, index, DXGI_FORMAT_R32_UINT, 0);
    if (!instance_count) {
        ID3D11DeviceContext_DrawIndexed(dx->context, count, 0, 0);
        return S_OK;
    }
    BOOL compact = constants->map_batch >= 2;
    BOOL extended = constants->map_batch == 3;
    UINT limit = extended ? GX_DX11_MAX_MAP_PLACEMENTS : GX_DX11_MAX_INSTANCES;
    if (instance_count > limit) return E_INVALIDARG;
    ID3D11Buffer *instance_buffer = extended ? dx->map_placements : dx->instances;
    D3D11_MAPPED_SUBRESOURCE mapped;
    HRESULT hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)instance_buffer,
        0, D3D11_MAP_WRITE_DISCARD, 0, &mapped);
    if (FAILED(hr)) return hr;
    memcpy(mapped.pData, instances, instance_count * sizeof(*instances));
    ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)instance_buffer, 0);
    if (!extended) ID3D11DeviceContext_VSSetConstantBuffers(dx->context, 2, 1, &dx->instances);
    if (constants->crowd_skin) {
        ID3D11DeviceContext_VSSetShaderResources(dx->context, 9, 1, &dx->crowd_palette_view);
    }
    if (constants->map_batch) {
        if (compact) {
            hr = compact_map_indices(dx, atlas, count, constants->map_max_indices, instance_count, extended);
            if (FAILED(hr)) return hr;
            if (extended) ID3D11DeviceContext_VSSetShaderResources(dx->context, 17, 1, &dx->map_placement_view);
        }
        ID3D11SamplerState *samplers[] = {dx->sampler, dx->wrap_sampler, dx->point_mip[0], dx->point_mip[1]};
        ID3D11DeviceContext_PSSetSamplers(dx->context, 2, ARRAYSIZE(samplers), samplers);
        ID3D11DeviceContext_VSSetShaderResources(dx->context, 18, 1, &atlas);
        ID3D11DeviceContext_DrawIndexed(dx->context, count, 0, 0);
        atlas = NULL;
        if (extended) ID3D11DeviceContext_VSSetShaderResources(dx->context, 17, 1, &atlas);
        ID3D11DeviceContext_VSSetShaderResources(dx->context, 18, 1, &atlas);
        ID3D11ShaderResourceView *empty[16] = {0};
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 32, slot_count, empty);
    }
    else ID3D11DeviceContext_DrawIndexedInstanced(dx->context, count, instance_count, 0, 0, 0);
    return S_OK;
}

HRESULT gx_dx11_terrain_indices(GXDX11 *dx, const UINT *indices, UINT count, ID3D11Buffer **buffer) {
    return immutable_buffer(dx, count * sizeof(*indices), D3D11_BIND_INDEX_BUFFER, indices, buffer);
}

HRESULT gx_dx11_draw_terrain(GXDX11 *dx, ID3D11Buffer *vertex, ID3D11Buffer *index, UINT count, BOOL static_geometry,
    ID3D11ShaderResourceView *tile, ID3D11ShaderResourceView *mask, ID3D11ShaderResourceView *light,
    ID3D11ShaderResourceView *blocks, const GXDX11DrawConstants *constants, BOOL blend,
    const GXDX11Range *ranges, UINT range_count, const GXDX11Instance *layers,
    ID3D11ShaderResourceView *const *tiles, ID3D11ShaderResourceView *const *masks, UINT layer_count) {
    if (!dx->target || !dx->vertex_shader) return E_FAIL;
    ID3D11PixelShader *pixel = blend ? dx->terrain_overlay : dx->terrain_base;
    bind_draw(dx, vertex, static_geometry, tile, blend ? mask : NULL, light, blocks, TRUE, blend ? 0 : -1, TRUE, constants, NULL, FALSE, TRUE, pixel);
    ID3D11DeviceContext_IASetIndexBuffer(dx->context, index, DXGI_FORMAT_R32_UINT, 0);
    if (layer_count) {
        D3D11_MAPPED_SUBRESOURCE mapped;
        HRESULT hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)dx->instances,
            0, D3D11_MAP_WRITE_DISCARD, 0, &mapped);
        if (FAILED(hr)) return hr;
        memcpy(mapped.pData, layers, layer_count * sizeof(*layers));
        ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)dx->instances, 0);
        ID3D11DeviceContext_VSSetConstantBuffers(dx->context, 2, 1, &dx->instances);
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 10, layer_count, tiles);
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 19, layer_count, masks);
        ID3D11DeviceContext_DrawIndexedInstanced(dx->context,
            range_count ? ranges[0].count : count, layer_count, range_count ? ranges[0].first : 0, 0, 0);
        ID3D11ShaderResourceView *empty[7] = {0};
        ID3D11DeviceContext_PSSetShaderResources(dx->context, 19, layer_count, empty);
        return S_OK;
    }
    if (range_count == 0) {
        ID3D11DeviceContext_DrawIndexed(dx->context, count, 0, 0);
    } else {
        for (UINT i = 0; i < range_count; ++i) {
            ID3D11DeviceContext_DrawIndexed(dx->context, ranges[i].count, ranges[i].first, 0);
        }
    }
    return S_OK;
}

void gx_dx11_release_buffer(ID3D11Buffer *buffer) {
    ID3D11Buffer_Release(buffer);
}

HRESULT gx_dx11_draw_sprites(GXDX11 *dx, const void *vertices, UINT count,
    ID3D11ShaderResourceView *texture, ID3D11ShaderResourceView *mask,
    ID3D11ShaderResourceView *const *slots, UINT count_slots,
    const GXDX11DrawConstants *constants, UINT blend, BOOL repeat) {
    if (blend >= ARRAYSIZE(dx->blend)) return E_INVALIDARG;
    const BOOL screen = constants->screen_size[0] > 0;
    HRESULT hr = screen ? stream_buffer(dx, D3D11_BIND_VERTEX_BUFFER, vertices, count, sizeof(GXDX11ScreenVertex),
        &dx->sprite_vertices, &dx->sprite_capacity) : stream_vertices(dx, vertices, count);
    if (FAILED(hr)) return hr;
    bind_draw(dx, screen ? dx->sprite_vertices : dx->vertices, FALSE, texture, mask, NULL, NULL, FALSE, (int)blend, repeat, constants, NULL, FALSE, FALSE, dx->pixel_shader);
    if (count_slots) ID3D11DeviceContext_PSSetShaderResources(dx->context, 10, count_slots, slots);
    ID3D11DeviceContext_Draw(dx->context, count, 0);
    return S_OK;
}

void gx_dx11_release_texture(ID3D11ShaderResourceView *view) {
    ID3D11ShaderResourceView_Release(view);
}

const char *gx_dx11_blob_text(ID3DBlob *blob) {
    return ID3D10Blob_GetBufferPointer(blob);
}

void gx_dx11_release_blob(ID3DBlob *blob) {
    ID3D10Blob_Release(blob);
}
