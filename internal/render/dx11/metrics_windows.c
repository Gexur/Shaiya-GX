#include "device_windows.h"

UINT64 gx_dx11_memory(GXDX11 *dx) {
    DXGI_QUERY_VIDEO_MEMORY_INFO memory;
    if (!dx->memory_adapter || FAILED(IDXGIAdapter3_QueryVideoMemoryInfo(dx->memory_adapter, 0,
        DXGI_MEMORY_SEGMENT_GROUP_LOCAL, &memory))) return 0;
    return memory.CurrentUsage;
}

static double read_timing(GXDX11 *dx) {
    if (!dx->timing_pending) return 0;
    GXDX11Timing *slot = &dx->timing[dx->timing_read];
    D3D11_QUERY_DATA_TIMESTAMP_DISJOINT clock;
    UINT64 start, end;
    const UINT flags = D3D11_ASYNC_GETDATA_DONOTFLUSH;
    HRESULT hr = ID3D11DeviceContext_GetData(dx->context, (ID3D11Asynchronous *)slot->clock, &clock, sizeof(clock), flags);
    if (hr == S_OK) hr = ID3D11DeviceContext_GetData(dx->context, (ID3D11Asynchronous *)slot->start, &start, sizeof(start), flags);
    if (hr == S_OK) hr = ID3D11DeviceContext_GetData(dx->context, (ID3D11Asynchronous *)slot->end, &end, sizeof(end), flags);
    if (hr == S_FALSE) return 0;
    dx->timing_read = (dx->timing_read + 1) % ARRAYSIZE(dx->timing);
    dx->timing_pending--;
    if (FAILED(hr) || clock.Disjoint || !clock.Frequency || end <= start) return 0;
    return 1000.0 * (double)(end - start) / (double)clock.Frequency;
}

double gx_dx11_begin_timing(GXDX11 *dx) {
    if (!dx->context || dx->timing_failed || dx->timing_active) return 0;
    double elapsed = read_timing(dx);
    if (dx->timing_pending == ARRAYSIZE(dx->timing)) return elapsed;
    GXDX11Timing *slot = &dx->timing[dx->timing_next];
    if (!slot->clock) {
        D3D11_QUERY_DESC desc = {D3D11_QUERY_TIMESTAMP_DISJOINT, 0};
        HRESULT hr = ID3D11Device_CreateQuery(dx->device, &desc, &slot->clock);
        desc.Query = D3D11_QUERY_TIMESTAMP;
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateQuery(dx->device, &desc, &slot->start);
        if (SUCCEEDED(hr)) hr = ID3D11Device_CreateQuery(dx->device, &desc, &slot->end);
        if (FAILED(hr)) {
            dx->timing_failed = TRUE;
            return elapsed;
        }
    }
    ID3D11DeviceContext_Begin(dx->context, (ID3D11Asynchronous *)slot->clock);
    ID3D11DeviceContext_End(dx->context, (ID3D11Asynchronous *)slot->start);
    dx->timing_active = TRUE;
    return elapsed;
}

void gx_dx11_end_timing(GXDX11 *dx) {
    if (!dx->timing_active) return;
    GXDX11Timing *slot = &dx->timing[dx->timing_next];
    ID3D11DeviceContext_End(dx->context, (ID3D11Asynchronous *)slot->end);
    ID3D11DeviceContext_End(dx->context, (ID3D11Asynchronous *)slot->clock);
    dx->timing_next = (dx->timing_next + 1) % ARRAYSIZE(dx->timing);
    dx->timing_pending++;
    dx->timing_active = FALSE;
}

void gx_dx11_release_timing(GXDX11 *dx) {
    for (UINT i = 0; i < ARRAYSIZE(dx->timing); ++i) {
        GXDX11Timing *slot = &dx->timing[i];
        if (slot->clock) ID3D11Query_Release(slot->clock);
        if (slot->start) ID3D11Query_Release(slot->start);
        if (slot->end) ID3D11Query_Release(slot->end);
    }
}
