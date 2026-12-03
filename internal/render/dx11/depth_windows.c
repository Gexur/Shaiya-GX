#include "device_windows.h"
#include <d3dcompiler.h>
#include <string.h>

HRESULT gx_dx11_init_depth_reader(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors) {
    ID3DBlob *code = NULL;
    HRESULT hr = D3DCompile(shader, length, "depth.hlsl", NULL, NULL, "depth_main",
        "cs_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &code, errors);
    if (FAILED(hr)) return hr;
    hr = ID3D11Device_CreateComputeShader(dx->device, ID3D10Blob_GetBufferPointer(code),
        ID3D10Blob_GetBufferSize(code), NULL, &dx->sample_depth);
    ID3D10Blob_Release(code);

    const D3D11_BUFFER_DESC coordinates = {
        .ByteWidth = 4 * sizeof(UINT), .BindFlags = D3D11_BIND_CONSTANT_BUFFER,
    };
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &coordinates, NULL, &dx->sample_coordinate);

    const D3D11_TEXTURE2D_DESC sample = {
        .Width = 1, .Height = 1, .MipLevels = 1, .ArraySize = 1,
        .Format = DXGI_FORMAT_R32_FLOAT, .SampleDesc = {1, 0},
        .BindFlags = D3D11_BIND_UNORDERED_ACCESS,
    };
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateTexture2D(dx->device, &sample, NULL, &dx->sample_result);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateUnorderedAccessView(dx->device,
        (ID3D11Resource *)dx->sample_result, NULL, &dx->sample_output);
    return hr;
}

static HRESULT request(GXDX11 *dx, ID3D11Texture2D **pixel, UINT x, UINT y) {
    if (!dx->depth_sample || !dx->sample_depth || x >= dx->width || y >= dx->height) return E_INVALIDARG;
    if (!*pixel) {
        const D3D11_TEXTURE2D_DESC staging = {
            .Width = 1, .Height = 1, .MipLevels = 1, .ArraySize = 1,
            .Format = DXGI_FORMAT_R32_FLOAT, .SampleDesc = {1, 0},
            .Usage = D3D11_USAGE_STAGING, .CPUAccessFlags = D3D11_CPU_ACCESS_READ,
        };
        HRESULT hr = ID3D11Device_CreateTexture2D(dx->device, &staging, NULL, pixel);
        if (FAILED(hr)) return hr;
    }

    ID3D11DeviceContext *ctx = dx->context;
    ID3D11ShaderResourceView *world_depth = dx->depth_sample;
    if (dx->scaled_depth_sample) {
        world_depth = dx->scaled_depth_sample;
        x = ((2 * x + 1) * dx->scaled_depth_width) / (2 * dx->width);
        y = ((2 * y + 1) * dx->scaled_depth_height) / (2 * dx->height);
    }
    const UINT coord[4] = {x, y, 0, 0};
    ID3D11DeviceContext_OMSetRenderTargets(ctx, 0, NULL, NULL);
    ID3D11DeviceContext_UpdateSubresource(ctx, (ID3D11Resource *)dx->sample_coordinate, 0, NULL, coord, 0, 0);
    ID3D11DeviceContext_CSSetShader(ctx, dx->sample_depth, NULL, 0);
    ID3D11DeviceContext_CSSetConstantBuffers(ctx, 0, 1, &dx->sample_coordinate);
    ID3D11DeviceContext_CSSetShaderResources(ctx, 0, 1, &world_depth);
    ID3D11DeviceContext_CSSetUnorderedAccessViews(ctx, 0, 1, &dx->sample_output, NULL);
    ID3D11DeviceContext_Dispatch(ctx, 1, 1, 1);
    ID3D11UnorderedAccessView *no_output = NULL;
    ID3D11ShaderResourceView *no_input = NULL;
    ID3D11DeviceContext_CSSetUnorderedAccessViews(ctx, 0, 1, &no_output, NULL);
    ID3D11DeviceContext_CSSetShaderResources(ctx, 0, 1, &no_input);
    ID3D11DeviceContext_CopyResource(ctx, (ID3D11Resource *)*pixel, (ID3D11Resource *)dx->sample_result);
    return S_OK;
}

static HRESULT read_sample(GXDX11 *dx, ID3D11Texture2D *pixel, UINT flags, float *value) {
    if (!pixel) return E_INVALIDARG;
    D3D11_MAPPED_SUBRESOURCE mapped;
    HRESULT hr = ID3D11DeviceContext_Map(dx->context, (ID3D11Resource *)pixel, 0, D3D11_MAP_READ, flags, &mapped);
    if (SUCCEEDED(hr)) {
        memcpy(value, mapped.pData, sizeof(*value));
        ID3D11DeviceContext_Unmap(dx->context, (ID3D11Resource *)pixel, 0);
    }
    return hr;
}

HRESULT gx_dx11_depth_at(GXDX11 *dx, UINT x, UINT y, float *value) {
    HRESULT hr = request(dx, &dx->depth_pixel, x, y);
    if (FAILED(hr)) return hr;
    return read_sample(dx, dx->depth_pixel, 0, value);
}

HRESULT gx_dx11_request_hover(GXDX11 *dx, UINT slot, UINT x, UINT y) {
    if (slot >= ARRAYSIZE(dx->hover_pixels)) return E_INVALIDARG;
    return request(dx, &dx->hover_pixels[slot], x, y);
}

HRESULT gx_dx11_poll_hover(GXDX11 *dx, UINT slot, float *value) {
    if (slot >= ARRAYSIZE(dx->hover_pixels)) return E_INVALIDARG;
    HRESULT hr = read_sample(dx, dx->hover_pixels[slot], D3D11_MAP_FLAG_DO_NOT_WAIT, value);
    if (hr == DXGI_ERROR_WAS_STILL_DRAWING) return S_FALSE;
    return hr;
}
