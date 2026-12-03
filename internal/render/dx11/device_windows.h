#ifndef GX_DX11_DEVICE_H
#define GX_DX11_DEVICE_H

#define COBJMACROS
#include <d3d11.h>
#include <dxgi1_4.h>

typedef struct {
    ID3D11Query *clock, *start, *end;
} GXDX11Timing;

typedef struct {
    ID3D11Device *device;
    ID3D11DeviceContext *context;
    ID3D11Query *finish_query;
    IDXGISwapChain1 *swap;
    IDXGIAdapter3 *memory_adapter;
    GXDX11Timing timing[6];
    UINT timing_next, timing_read, timing_pending;
    BOOL timing_active, timing_failed;
    ID3D11RenderTargetView *target;
    ID3D11RenderTargetView *window_target;
    ID3D11ShaderResourceView *window_color;
    ID3D11DepthStencilView *depth;
    ID3D11DepthStencilView *preview_depth;
    D3D11_VIEWPORT preview_viewport;
    ID3D11ShaderResourceView *depth_sample;
    ID3D11ShaderResourceView *scaled_depth_sample;
    UINT scaled_depth_width, scaled_depth_height;
    ID3D11Texture2D *depth_texture;
    ID3D11Texture2D *depth_pixel;
    ID3D11ComputeShader *sample_depth;
    ID3D11Buffer *sample_coordinate;
    ID3D11Texture2D *sample_result;
    ID3D11UnorderedAccessView *sample_output;
    ID3D11Texture2D *hover_pixels[3];
    ID3D11VertexShader *vertex_shader, *crowd_vertex;
    ID3D11PixelShader *pixel_shader;
    ID3D11PixelShader *model_shader;
    ID3D11VertexShader *map_vertex, *map_effect_vertex, *map_skin_vertex, *map_cloth_vertex;
    ID3D11ComputeShader *map_compact;
    ID3D11Buffer *map_placements, *map_index_output;
    ID3D11ShaderResourceView *map_placement_view;
    ID3D11UnorderedAccessView *map_index_view;
    UINT map_index_capacity;
    ID3D11PixelShader *map_pixel, *map_effect_pixel, *map_skin_pixel;
    ID3D11VertexShader *terrain_vertex;
    ID3D11PixelShader *terrain_base;
    ID3D11PixelShader *terrain_overlay;
    ID3D11InputLayout *layout, *static_layout;
    ID3D11VertexShader *static_vertex, *static_terrain_vertex, *cloth_vertex;
    ID3D11InputLayout *sprite_layout;
    ID3D11VertexShader *sprite_vertex;
    ID3D11Buffer *sprite_vertices;
    UINT sprite_capacity;
    ID3D11VertexShader *fullscreen_shader;
    ID3D11PixelShader *post_shader;
    ID3D11PixelShader *resolve_depth_shader;
    ID3D11Buffer *post_constants;
    ID3D11ShaderResourceView *post_source;
    ID3D11RenderTargetView *glow_targets[2];
    ID3D11ShaderResourceView *glow_inputs[2];
    ID3D11BlendState *glow_blend;
    ID3D11Buffer *vertices;
    ID3D11Buffer *indices;
    UINT index_capacity;
    ID3D11Buffer *transform;
    ID3D11Buffer *palette;
    ID3D11Buffer *instances;
    ID3D11Buffer *crowd_palette;
    ID3D11ShaderResourceView *crowd_palette_view;
    UINT crowd_palette_capacity;
    ID3D11ShaderResourceView *white;
    ID3D11SamplerState *sampler;
    ID3D11SamplerState *wrap_sampler;
    ID3D11RasterizerState *raster;
    ID3D11RasterizerState *raster_cull;
    ID3D11RasterizerState *raster_project[2];
    ID3D11SamplerState *point_mip[2];
    ID3D11DepthStencilState *no_depth;
    ID3D11DepthStencilState *read_depth[2];
    ID3D11DepthStencilState *write_depth[2];
    ID3D11BlendState *opaque;
    ID3D11BlendState *blend[3];
    ID3D11BlendState *effect_blend[11][11];
    UINT vertex_capacity;
    DXGI_ADAPTER_DESC adapter;
    UINT width;
    UINT height;
    BOOL reverse_depth;
} GXDX11;

typedef struct {
    ID3D11RenderTargetView *target;
    ID3D11DepthStencilView *depth;
    UINT width, height;
    BOOL reverse_depth;
} GXDX11Capture;

typedef struct {
    ID3D11RenderTargetView *color;
    ID3D11DepthStencilView *depth;
    ID3D11ShaderResourceView *texture;
    ID3D11ShaderResourceView *depth_sample;
    ID3D11RenderTargetView *resolved_depth;
    ID3D11ShaderResourceView *resolved_depth_sample;
    UINT width, height, samples;
} GXDX11Target;

UINT gx_dx11_scene_samples(GXDX11 *dx);
HRESULT gx_dx11_new_scene_target(GXDX11 *dx, UINT width, UINT height, UINT samples, GXDX11Target *target);
HRESULT gx_dx11_resolve_scene(GXDX11 *dx, const GXDX11Target *source);
HRESULT gx_dx11_new_target(GXDX11 *dx, UINT width, UINT height, GXDX11Target *target);
void gx_dx11_free_target(GXDX11Target *target);
HRESULT gx_dx11_copy_color(GXDX11 *dx, UINT x, UINT y, UINT width, UINT height, ID3D11ShaderResourceView **copy);
HRESULT gx_dx11_begin_capture(GXDX11 *dx, const GXDX11Target *target, GXDX11Capture *capture, BOOL reverse, const float *clear);
void gx_dx11_end_capture(GXDX11 *dx, const GXDX11Capture *capture);
HRESULT gx_dx11_open(GXDX11 *dx, HWND window, UINT width, UINT height);
HRESULT gx_dx11_resize(GXDX11 *dx, UINT width, UINT height);
HRESULT gx_dx11_clear_color(GXDX11 *dx, float r, float g, float b, float a);
HRESULT gx_dx11_clear(GXDX11 *dx, float r, float g, float b, float a);
HRESULT gx_dx11_preview(GXDX11 *dx, float x, float y, float width, float height);
void gx_dx11_end_preview(GXDX11 *dx);
double gx_dx11_begin_timing(GXDX11 *dx);
void gx_dx11_end_timing(GXDX11 *dx);
void gx_dx11_release_timing(GXDX11 *dx);
UINT64 gx_dx11_memory(GXDX11 *dx);
HRESULT gx_dx11_finish(GXDX11 *dx);
HRESULT gx_dx11_present(GXDX11 *dx, UINT interval);
HRESULT gx_dx11_read(GXDX11 *dx, void *pixels);
HRESULT gx_dx11_init_post(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors);
HRESULT gx_dx11_brightness(GXDX11 *dx, float exponent);
HRESULT gx_dx11_glow(GXDX11 *dx, UINT level);
void gx_dx11_release_post_targets(GXDX11 *dx);
HRESULT gx_dx11_init_depth_reader(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors);
HRESULT gx_dx11_request_hover(GXDX11 *dx, UINT slot, UINT x, UINT y);
HRESULT gx_dx11_poll_hover(GXDX11 *dx, UINT slot, float *value);
HRESULT gx_dx11_depth_at(GXDX11 *dx, UINT x, UINT y, float *value);
void gx_dx11_close(GXDX11 *dx);

typedef struct {
    float position[4];
    float normal[3];
    float uv[2];
    float uv2[2];
    float color[4];
    float flat;
    float label_depth;
    float weights[3];
    UINT bones[3];
    UINT texture_slot;
} GXDX11Vertex;

typedef struct {
    float position[3], normal[3], uv[2], uv2[2];
} GXDX11StaticVertex;

typedef struct {
    float position[2], uv[2], color[4], label[2];
    UINT texture_slot;
} GXDX11ScreenVertex;

typedef struct {
    float transform[16];
    float tint[4];
    float alpha_ref;
    float grayscale;
    float portrait;
    UINT sprite_slots;
    float circle[4];
    float tile_size;
    float has_light;
    UINT layer_bit;
    UINT bone_count;
    float uv_offset[2];
    float lightmapped;
    float tiled_diffuse;
    UINT name_depth;
    UINT use_instances;
    UINT reverse_depth;
    UINT crowd_skin;
    float world[16];
    float view_depth[4];
    float light_ambient[4];
    float fog_start_color[4];
    float clip_plane[4];
    float fog_end;
    float lit;
    float corpse_fade;
    float replace_alpha;
    UINT shadow_mode;
    float name_depth_scale[2];
    UINT map_max_indices;
    float water_viewport[4];
    float water_reflect;
    float water_time;
    UINT water_normals;
    UINT water_below;
    float screen_size[2];
    UINT map_batch;
    UINT terrain_layers;
    UINT packed_crowd_mode, padding[3];
} GXDX11DrawConstants;

HRESULT gx_dx11_init_draw(GXDX11 *dx, const char *shader, size_t length, ID3DBlob **errors);
HRESULT gx_dx11_texture(GXDX11 *dx, UINT width, UINT height, DXGI_FORMAT format, UINT levels,
    const D3D11_SUBRESOURCE_DATA *source, ID3D11ShaderResourceView **view);
HRESULT gx_dx11_draw(GXDX11 *dx, const GXDX11Vertex *vertices, UINT count, ID3D11ShaderResourceView *texture, BOOL depth);
HRESULT gx_dx11_stream_indices(GXDX11 *dx, const UINT *indices, UINT count);
BOOL gx_dx11_can_compact_map(void);
HRESULT gx_dx11_map_atlas(GXDX11 *dx, const float *vertices, UINT first, UINT count, UINT capacity, ID3D11ShaderResourceView **view);
HRESULT gx_dx11_stream_mesh(GXDX11 *dx, const GXDX11Vertex *vertices, UINT vertex_count,
    const UINT *indices, UINT index_count);
HRESULT gx_dx11_mesh(GXDX11 *dx, const void *vertices, UINT vertex_count, UINT stride,
    const UINT *indices, UINT index_count, ID3D11Buffer **vertex, ID3D11Buffer **index);
HRESULT gx_dx11_terrain_indices(GXDX11 *dx, const UINT *indices, UINT count, ID3D11Buffer **buffer);
typedef struct { UINT first, count; } GXDX11Range;
typedef struct {
    float transform[16], world[16], view_depth[4], tint[4];
    INT palette[4];
} GXDX11Instance;

HRESULT gx_dx11_draw_terrain(GXDX11 *dx, ID3D11Buffer *vertex, ID3D11Buffer *index, UINT count, BOOL static_geometry,
    ID3D11ShaderResourceView *tile, ID3D11ShaderResourceView *mask, ID3D11ShaderResourceView *light,
    ID3D11ShaderResourceView *blocks, const GXDX11DrawConstants *constants, BOOL blend,
    const GXDX11Range *ranges, UINT range_count, const GXDX11Instance *layers,
    ID3D11ShaderResourceView *const *tiles, ID3D11ShaderResourceView *const *masks, UINT layer_count);
HRESULT gx_dx11_crowd_data(GXDX11 *dx, const float *data, UINT count);
HRESULT gx_dx11_palette(GXDX11 *dx, const void *matrices);
#define GX_DX11_MAX_INSTANCES 256
#define GX_DX11_MAX_MAP_PLACEMENTS 2048

typedef struct {
    ID3D11ShaderResourceView *reflection;
    ID3D11ShaderResourceView *background;
    ID3D11ShaderResourceView *normal_a;
    ID3D11ShaderResourceView *normal_b;
} GXDX11Water;

HRESULT gx_dx11_draw_mesh(GXDX11 *dx, ID3D11Buffer *vertex, ID3D11Buffer *index,
    UINT count, BOOL static_geometry, ID3D11ShaderResourceView *texture, ID3D11ShaderResourceView *light, const GXDX11Water *water,
    const GXDX11DrawConstants *constants, int blend, BOOL repeat, BOOL no_depth, int source, int destination, BOOL cull_back, BOOL point_mip, const GXDX11Instance *instances, UINT instance_count, ID3D11ShaderResourceView *const *slots, UINT slot_count, ID3D11ShaderResourceView *atlas);
void gx_dx11_release_buffer(ID3D11Buffer *buffer);
HRESULT gx_dx11_draw_sprites(GXDX11 *dx, const void *vertices, UINT count,
    ID3D11ShaderResourceView *texture, ID3D11ShaderResourceView *mask,
    ID3D11ShaderResourceView *const *slots, UINT count_slots,
    const GXDX11DrawConstants *constants, UINT blend, BOOL repeat);
void gx_dx11_release_texture(ID3D11ShaderResourceView *view);
const char *gx_dx11_blob_text(ID3DBlob *blob);
void gx_dx11_release_blob(ID3DBlob *blob);

#endif
