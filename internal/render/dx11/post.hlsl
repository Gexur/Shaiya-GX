Texture2D frameColor : register(t0);
SamplerState linearSampler : register(s0);

cbuffer PostConstants : register(b0) {
    float exponent;
    float2 targetSize;
    uint mode;
};

float4 fullscreen_vertex(uint id : SV_VertexID) : SV_POSITION {
    return float4(id == 1 ? 3.0 : -1.0, id == 2 ? -3.0 : 1.0, 0, 1);
}

float4 post_pixel(float4 position : SV_POSITION) : SV_TARGET {
    if (mode == 1) {
        return frameColor.SampleLevel(linearSampler, position.xy / targetSize, 0);
    }
    if (mode >= 2) {
        const int2 offsets[5] = {int2(-1, 0), int2(1, 0), int2(0, 1), int2(0, -1), int2(0, 0)};
        float3 sum = 0;
        for (int i = 0; i < 5; i++) {
            int2 at = int2(position.xy) + offsets[i];
            if (any(at < 0) || any(at >= int2(targetSize))) continue;
            float3 color = frameColor.Load(int3(at, 0)).rgb * 255.0;
            float weight = mode == 2 ? (i == 4 ? 17.0 : 22.0) : (i == 4 ? 35.0 : 44.0);
            sum = clamp(round(sum + color * (weight / 255.0)), 0.0, 255.0);
        }
        return float4(sum / 255.0, 1);
    }
    float3 color = frameColor.Load(int3(int2(position.xy), 0)).rgb;
    color = clamp(floor(pow(color * (255.0 / 256.0), exponent) * 255.0 + 10.0), 0.0, 255.0) / 255.0;
    return float4(color, 1.0);
}

Texture2DMS<float> multisampleDepth : register(t0);

float resolve_depth_pixel(float4 position : SV_POSITION) : SV_TARGET {
    int2 pixel = int2(position.xy);
    bool reversed = exponent != 0.0;
    float depth = multisampleDepth.Load(pixel, 0);
    for (uint sampleIndex = 1; sampleIndex < mode; sampleIndex++) {
        float sampleDepth = multisampleDepth.Load(pixel, sampleIndex);
        depth = reversed ? max(depth, sampleDepth) : min(depth, sampleDepth);
    }
    return depth;
}
