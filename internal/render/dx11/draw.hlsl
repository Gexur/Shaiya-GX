struct Vertex {
    float4 position : POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    float flatColor : TEXCOORD1;
};

struct Fragment {
    float4 position : SV_POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    nointerpolation float flatColor : TEXCOORD1;
};

cbuffer DrawConstants : register(b0) {
    column_major float4x4 clipFromObject;
    float4 tint;
    float alphaRef;
    float grayscale;
    float portrait;
    float padding;
    float4 circle;
};

Texture2D diffuse : register(t0);
Texture2D portraitMask : register(t1);
SamplerState diffuseSampler : register(s0);

Fragment vertex_main(Vertex vertex) {
    Fragment output;
    output.position = mul(clipFromObject, vertex.position);
    output.uv = vertex.uv;
    output.color = vertex.color;
    output.flatColor = vertex.flatColor;
    return output;
}

float4 pixel_main(Fragment fragment) : SV_TARGET {
    float4 sampleColor = diffuse.Sample(diffuseSampler, fragment.uv);
    if (portrait != 0) {
        float2 dx = ddx(fragment.uv);
        float2 dy = ddy(fragment.uv);
        sampleColor = 0;
        for (int y = 0; y < 4; y++) {
            for (int x = 0; x < 4; x++) {
                float2 offset = (float2(x, y) + 0.5) / 4.0 - 0.5;
                sampleColor += diffuse.Sample(diffuseSampler, saturate(fragment.uv + offset.x * dx + offset.y * dy));
            }
        }
        sampleColor *= 1.0 / 16.0;
        if (portrait == 1) {
            sampleColor.a *= portraitMask.Sample(diffuseSampler, fragment.uv).a;
        } else {
            sampleColor.a *= 1.0 - smoothstep(0.88, 0.96, length((fragment.uv - 0.5) * 2.0));
        }
    }
    float4 color = (fragment.flatColor != 0 ? float4(1, 1, 1, 1) : sampleColor) * fragment.color * tint;
    if (grayscale != 0) color.rgb = dot(color.rgb, float3(0.299, 0.587, 0.114));
    if (circle.z > 0) {
        float radius = length(fragment.position.xy - circle.xy);
        color.a *= 1.0 - smoothstep(circle.z - circle.w, circle.z, radius);
    }
    clip(color.a - alphaRef);
    return color;
}
