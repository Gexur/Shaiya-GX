#include "device_windows.h"
#include <string.h>

static void release_target(GXDX11 *dx) {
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
    ID3D11Texture2D_Release(buffer);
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
        .BufferUsage = DXGI_USAGE_RENDER_TARGET_OUTPUT,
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
    if (SUCCEEDED(hr)) hr = IDXGIFactory2_CreateSwapChainForHwnd(factory,
        (IUnknown *)dx->device, window, &desc, NULL, NULL, &dx->swap);
    if (SUCCEEDED(hr)) hr = IDXGIFactory2_MakeWindowAssociation(factory, window, DXGI_MWA_NO_ALT_ENTER);
    if (factory) IDXGIFactory2_Release(factory);
    if (adapter) IDXGIAdapter_Release(adapter);
    if (dxgi) IDXGIDevice_Release(dxgi);
    if (SUCCEEDED(hr)) hr = create_target(dx);
    if (FAILED(hr)) {
        gx_dx11_close(dx);
        return hr;
    }
    dx->width = width;
    dx->height = height;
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

HRESULT gx_dx11_clear(GXDX11 *dx, float r, float g, float b, float a) {
    if (!dx->target) return E_FAIL;
    const float color[] = {r, g, b, a};
    ID3D11DeviceContext_ClearRenderTargetView(dx->context, dx->target, color);
    return S_OK;
}

HRESULT gx_dx11_present(GXDX11 *dx, UINT interval) {
    if (!dx->target) return E_FAIL;
    return IDXGISwapChain1_Present(dx->swap, interval, 0);
}

void gx_dx11_close(GXDX11 *dx) {
    release_target(dx);
    if (dx->swap) IDXGISwapChain1_Release(dx->swap);
    if (dx->context) ID3D11DeviceContext_Release(dx->context);
    if (dx->device) ID3D11Device_Release(dx->device);
    memset(dx, 0, sizeof(*dx));
}
