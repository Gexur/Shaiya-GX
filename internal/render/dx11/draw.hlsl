struct Vertex {
    float4 position : POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
};

struct Fragment {
    float4 position : SV_POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
};

cbuffer DrawConstants : register(b0) {
    column_major float4x4 clipFromObject;
    float4 tint;
    float alphaRef;
};

Texture2D diffuse : register(t0);
SamplerState diffuseSampler : register(s0);

Fragment vertex_main(Vertex vertex) {
    Fragment output;
    output.position = mul(clipFromObject, vertex.position);
    output.uv = vertex.uv;
    output.color = vertex.color;
    return output;
}

float4 pixel_main(Fragment fragment) : SV_TARGET {
    float4 color = diffuse.Sample(diffuseSampler, fragment.uv) * fragment.color * tint;
    clip(color.a - alphaRef);
    return color;
}
