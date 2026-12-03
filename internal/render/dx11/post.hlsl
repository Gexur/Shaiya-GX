Texture2D frameColor : register(t0);

cbuffer PostConstants : register(b0) {
    float exponent;
};

float4 fullscreen_vertex(uint id : SV_VertexID) : SV_POSITION {
    return float4(id == 1 ? 3.0 : -1.0, id == 2 ? -3.0 : 1.0, 0, 1);
}

float4 brightness_pixel(float4 position : SV_POSITION) : SV_TARGET {
    float3 color = frameColor.Load(int3(int2(position.xy), 0)).rgb;
    color = clamp(floor(pow(color * (255.0 / 256.0), exponent) * 255.0 + 10.0), 0.0, 255.0) / 255.0;
    return float4(color, 1.0);
}
