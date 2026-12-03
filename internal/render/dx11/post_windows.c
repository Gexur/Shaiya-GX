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
            "brightness_pixel", "ps_5_0", D3DCOMPILE_OPTIMIZATION_LEVEL3, 0, &pixel, errors);
    }
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateVertexShader(dx->device,
        ID3D10Blob_GetBufferPointer(vertex), ID3D10Blob_GetBufferSize(vertex), NULL, &dx->fullscreen_shader);
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreatePixelShader(dx->device,
        ID3D10Blob_GetBufferPointer(pixel), ID3D10Blob_GetBufferSize(pixel), NULL, &dx->brightness_shader);
    if (vertex) ID3D10Blob_Release(vertex);
    if (pixel) ID3D10Blob_Release(pixel);
    const D3D11_BUFFER_DESC desc = {
        .ByteWidth = 16, .Usage = D3D11_USAGE_DEFAULT, .BindFlags = D3D11_BIND_CONSTANT_BUFFER,
    };
    if (SUCCEEDED(hr)) hr = ID3D11Device_CreateBuffer(dx->device, &desc, NULL, &dx->post_constants);
    return hr;
}

HRESULT gx_dx11_brightness(GXDX11 *dx, float exponent) {
    if (!dx->brightness_shader) return E_FAIL;
    HRESULT hr = gx_dx11_copy_color(dx, 0, 0, dx->width, dx->height, &dx->brightness_source);
    if (FAILED(hr)) return hr;

    ID3D11DeviceContext *ctx = dx->context;
    const float constants[4] = {exponent, 0, 0, 0};
    const D3D11_VIEWPORT viewport = {0, 0, (float)dx->width, (float)dx->height, 0, 1};
    ID3D11DeviceContext_UpdateSubresource(ctx, (ID3D11Resource *)dx->post_constants, 0, NULL, constants, 0, 0);
    ID3D11DeviceContext_IASetInputLayout(ctx, NULL);
    ID3D11DeviceContext_IASetPrimitiveTopology(ctx, D3D11_PRIMITIVE_TOPOLOGY_TRIANGLELIST);
    ID3D11DeviceContext_VSSetShader(ctx, dx->fullscreen_shader, NULL, 0);
    ID3D11DeviceContext_PSSetShader(ctx, dx->brightness_shader, NULL, 0);
    ID3D11DeviceContext_PSSetConstantBuffers(ctx, 0, 1, &dx->post_constants);
    ID3D11DeviceContext_PSSetShaderResources(ctx, 0, 1, &dx->brightness_source);
    ID3D11DeviceContext_RSSetState(ctx, dx->raster);
    ID3D11DeviceContext_RSSetViewports(ctx, 1, &viewport);
    ID3D11DeviceContext_OMSetRenderTargets(ctx, 1, &dx->target, NULL);
    ID3D11DeviceContext_OMSetDepthStencilState(ctx, dx->no_depth, 0);
    ID3D11DeviceContext_OMSetBlendState(ctx, dx->opaque, NULL, UINT_MAX);
    ID3D11DeviceContext_Draw(ctx, 3, 0);
    ID3D11ShaderResourceView *empty = NULL;
    ID3D11DeviceContext_PSSetShaderResources(ctx, 0, 1, &empty);
    return S_OK;
}
