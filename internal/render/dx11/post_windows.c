#include "device_windows.h"
#include <d3dcompiler.h>

HRESULT gx_dx11_init_post(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors) {
    ID3DBlob *vertex = NULL, *pixel = NULL;
    HRESULT hr = D3DCompile(shader, length, "gx_post.hlsl", NULL, NULL,
        "fullscreen_vertex", "vs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &vertex, errors);
    if (SUCCEEDED(hr)) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        hr = D3DCompile(shader, length, "gx_post.hlsl", NULL, NULL,
            "post_pixel", "ps_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &pixel, errors);
    }
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
        ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->fullscreen_shader);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreatePixelShader(dx->device,
        ID3D10Blob_GetBufferPointer(pixel), ID3D10Blob_GetBufferSize(pixel), NULL, &dx->post_shader);
    if (SUCCEEDED(hr) && gx_dx11_scene_samples(dx) > 1) {
        if (*errors) {
            ID3D10Blob_Release(*errors);
            *errors = NULL;
        }
        ID3D10Blob_Release(pixel);
        pixel = NULL;
        hr = D3DCompile(shader, length, "gx_post.hlsl", NULL, NULL,
            "resolve_depth_pixel", "ps_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &pixel, errors);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreatePixelShader(dx->device,
            ID3D10Blob_GetBufferPointer(pixel), ID3D10Blob_GetBufferSize(pixel), NULL, &dx->resolve_depth_shader);
    }
    if (vertex) ID3D10Blob_Release(vertex);
    if (pixel) ID3D10Blob_Release(pixel);
    const D3D11_BUFFER_DESC desc = {
        .ByteWidth = 16, .Usage = D3D11_USAGE_DEFAULT, .BindFlags = D3D11_BIND_CONSTANT_BUFFER,
    };
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &desc, NULL, &dx->post_constants);
    const D3D11_BLEND_DESC blend = {.RenderTarget = {{
        .BlendEnable = TRUE, .SrcBlend = D3D11_BLEND_SRC_COLOR, .DestBlend = D3D11_BLEND_ONE,
        .BlendOp = D3D11_BLEND_OP_ADD, .SrcBlendAlpha = D3D11_BLEND_ONE,
        .DestBlendAlpha = D3D11_BLEND_ZERO, .BlendOpAlpha = D3D11_BLEND_OP_ADD,
        .RenderTargetWriteMask = D3D11_COLOR_WRITE_ENABLE_RED | D3D11_COLOR_WRITE_ENABLE_GREEN | D3D11_COLOR_WRITE_ENABLE_BLUE,
    }}};
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBlendState(dx->device, &blend, &dx->glow_blend);
    return hr;
}

typedef struct {
    float exponent, width, height;
    UINT mode;
} PostConstants;

static void fullscreen(GXDX11 *dx, ID3D11ShaderResourceView *source, ID3D11RenderTargetView *target,
    ID3D11BlendState *blend, const PostConstants *constants, ID3D11PixelShader *shader) {
    ID3D11DeviceContext *ctx = dx->context;
    const D3D11_VIEWPORT viewport = {0, 0, constants->width, constants->height, 0, 1};
    ID3D11DeviceContext_UpdateSubresource(ctx, (ID3D11Resource *)dx->post_constants, 0, NULL, constants, 0, 0);
    ID3D11DeviceContext_IASetInputLayout(ctx, NULL);
    ID3D11DeviceContext_IASetPrimitiveTopology(ctx, D3D11_PRIMITIVE_TOPOLOGY_TRIANGLELIST);
    ID3D11DeviceContext_VSSetShader(ctx, dx->fullscreen_shader, NULL, 0);
    ID3D11DeviceContext_PSSetShader(ctx, shader, NULL, 0);
    ID3D11DeviceContext_PSSetConstantBuffers(ctx, 0, 1, &dx->post_constants);
    ID3D11DeviceContext_OMSetRenderTargets(ctx, 1, &target, NULL);
    ID3D11DeviceContext_PSSetShaderResources(ctx, 0, 1, &source);
    ID3D11DeviceContext_PSSetSamplers(ctx, 0, 1, &dx->sampler);
    ID3D11DeviceContext_RSSetState(ctx, dx->raster);
    ID3D11DeviceContext_RSSetViewports(ctx, 1, &viewport);
    ID3D11DeviceContext_OMSetDepthStencilState(ctx, dx->no_depth, 0);
    ID3D11DeviceContext_OMSetBlendState(ctx, blend, NULL, UINT_MAX);
    ID3D11DeviceContext_Draw(ctx, 3, 0);
    ID3D11ShaderResourceView *empty = NULL;
    ID3D11DeviceContext_PSSetShaderResources(ctx, 0, 1, &empty);
}

static HRESULT copy_post_source(GXDX11 *dx) {
    if (!dx->post_shader) return E_FAIL;
    return gx_dx11_copy_color(dx, 0, 0, dx->width, dx->height, &dx->post_source);
}

HRESULT gx_dx11_brightness(GXDX11 *dx, float exponent) {
    HRESULT hr = copy_post_source(dx);
    if (FAILED(hr)) return hr;
    const PostConstants constants = {exponent, (float)dx->width, (float)dx->height, 0};
    fullscreen(dx, dx->post_source, dx->target, dx->opaque, &constants, dx->post_shader);
    return S_OK;
}

void gx_dx11_release_post_targets(GXDX11 *dx) {
    if (dx->post_source) {
        ID3D11ShaderResourceView_Release(dx->post_source);
        dx->post_source = NULL;
    }
    for (UINT i = 0; i < ARRAYSIZE(dx->glow_targets); ++i) {
        if (dx->glow_targets[i]) ID3D11RenderTargetView_Release(dx->glow_targets[i]);
        if (dx->glow_inputs[i]) ID3D11ShaderResourceView_Release(dx->glow_inputs[i]);
        dx->glow_targets[i] = NULL;
        dx->glow_inputs[i] = NULL;
    }
}

static HRESULT init_glow_targets(GXDX11 *dx, UINT width, UINT height) {
    if (dx->glow_inputs[1]) return S_OK;
    const D3D11_TEXTURE2D_DESC desc = {
        .Width = width, .Height = height, .MipLevels = 1, .ArraySize = 1,
        .Format = DXGI_FORMAT_R8G8B8A8_UNORM, .SampleDesc = {1, 0},
        .BindFlags = D3D11_BIND_RENDER_TARGET | D3D11_BIND_SHADER_RESOURCE,
    };
    for (UINT i = 0; i < ARRAYSIZE(dx->glow_targets); ++i) {
        ID3D11Texture2D *texture = NULL;
        HRESULT hr = ID3D11Device_CreateTexture2D(dx->device, &desc, NULL, &texture);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateRenderTargetView(dx->device,
            (ID3D11Resource *)texture, NULL, &dx->glow_targets[i]);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateShaderResourceView(dx->device,
            (ID3D11Resource *)texture, NULL, &dx->glow_inputs[i]);
        if (texture) ID3D11Texture2D_Release(texture);
        if (FAILED(hr)) {
            gx_dx11_release_post_targets(dx);
            return hr;
        }
    }
    return S_OK;
}

HRESULT gx_dx11_glow(GXDX11 *dx, UINT level) {
    if (!level) return S_OK;
    if (!dx->target) return E_FAIL;
    UINT width = max(1, dx->width / 2), height = max(1, dx->height / 2);
    HRESULT hr = init_glow_targets(dx, width, height);
    if (FAILED(hr)) return hr;
    ID3D11ShaderResourceView *source = dx->target == dx->window_target ? dx->window_color : NULL;
    if (!source) {
        hr = copy_post_source(dx);
        if (FAILED(hr)) return hr;
        source = dx->post_source;
    }

    PostConstants constants = {0, (float)width, (float)height, 1};
    fullscreen(dx, source, dx->glow_targets[0], dx->opaque, &constants, dx->post_shader);
    constants.mode = level == 1 ? 2 : 3;
    fullscreen(dx, dx->glow_inputs[0], dx->glow_targets[1], dx->opaque, &constants, dx->post_shader);
    constants = (PostConstants){0, (float)dx->width, (float)dx->height, 1};
    fullscreen(dx, dx->glow_inputs[1], dx->target, dx->glow_blend, &constants, dx->post_shader);
    return S_OK;
}


HRESULT gx_dx11_resolve_scene(GXDX11 *dx, const GXDX11Target *source) {
    if (!dx->target || !source->depth_sample) return E_INVALIDARG;
    ID3D11ShaderResourceView *depth = source->depth_sample;
    const BOOL direct = source->samples > 1 && source->width == dx->width && source->height == dx->height;
    if (source->samples > 1) {
        ID3D11Resource *multisample = NULL, *resolved = NULL;
        ID3D11RenderTargetView_GetResource(source->color, &multisample);
        if (direct) ID3D11RenderTargetView_GetResource(dx->target, &resolved);
        else ID3D11ShaderResourceView_GetResource(source->texture, &resolved);
        ID3D11DeviceContext_ResolveSubresource(dx->context, resolved, 0, multisample, 0, DXGI_FORMAT_R8G8B8A8_UNORM);
        ID3D11Resource_Release(resolved);
        ID3D11Resource_Release(multisample);
        const PostConstants depth_constants = {
            dx->reverse_depth ? 1.0f : 0.0f, (float)source->width, (float)source->height, source->samples,
        };
        fullscreen(dx, depth, source->resolved_depth, dx->opaque, &depth_constants, dx->resolve_depth_shader);
        depth = source->resolved_depth_sample;
    }
    const PostConstants constants = {0, (float)dx->width, (float)dx->height, 1};
    if (!direct) fullscreen(dx, source->texture, dx->target, dx->opaque, &constants, dx->post_shader);
    dx->scaled_depth_sample = depth;
    dx->scaled_depth_width = source->width;
    dx->scaled_depth_height = source->height;
    return S_OK;
}
