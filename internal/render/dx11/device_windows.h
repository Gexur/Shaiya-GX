#ifndef GX_DX11_DEVICE_H
#define GX_DX11_DEVICE_H

#define COBJMACROS
#include <d3d11.h>
#include <dxgi1_2.h>

typedef struct {
    ID3D11Device *device;
    ID3D11DeviceContext *context;
    IDXGISwapChain1 *swap;
    ID3D11RenderTargetView *target;
    DXGI_ADAPTER_DESC adapter;
    UINT width;
    UINT height;
} GXDX11;

HRESULT gx_dx11_open(GXDX11 *dx, HWND window, UINT width, UINT height);
HRESULT gx_dx11_resize(GXDX11 *dx, UINT width, UINT height);
HRESULT gx_dx11_clear(GXDX11 *dx, float r, float g, float b, float a);
HRESULT gx_dx11_present(GXDX11 *dx, UINT interval);
void gx_dx11_close(GXDX11 *dx);

#endif
