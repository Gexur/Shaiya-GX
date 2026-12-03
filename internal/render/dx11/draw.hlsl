struct Vertex {
    float4 position : POSITION;
    float3 normal : NORMAL;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    float flatColor : TEXCOORD1;
    float3 weights : BLENDWEIGHT;
    uint3 bones : BLENDINDICES;
    float2 uv2 : TEXCOORD2;
    float labelDepth : TEXCOORD3;
    uint textureSlot : TEXCOORD4;
};

struct Fragment {
    float4 position : SV_POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    nointerpolation float flatColor : TEXCOORD1;
    float2 worldXZ : TEXCOORD2;
    float2 uv2 : TEXCOORD3;
    nointerpolation float labelDepth : TEXCOORD4;
    float4 scene : TEXCOORD5;
    nointerpolation uint textureSlot : TEXCOORD6;
};

cbuffer DrawConstants : register(b0) {
    column_major float4x4 clipFromObject;
    float4 tint;
    float alphaRef;
    float grayscale;
    float portrait;
    uint spriteSlots;
    float4 circle;
    float tileSize;
    float hasLight;
    uint layerBit;
    uint boneCount;
    float2 uvOffset;
    float lightmapped;
    float tiledDiffuse;
    uint nameDepth;
    uint useInstances;
    uint reverseDepth;
    uint crowdSkin;
    column_major float4x4 world;
    float4 viewDepth;
    float4 lightAmbient;
    float4 fogStartColor;
    float4 clipPlane;
    float fogEnd;
    float lit;
    float corpseFade;
    float replaceAlpha;
    uint shadowMode;
    float2 nameDepthScale;
    float shadowPadding;
    float4 waterViewport;
    float waterReflect;
    float waterTime;
    uint waterNormals;
    uint waterBelow;
    float2 screenSize;
    float2 screenPadding;
};

cbuffer SkinPalette : register(b1) {
    column_major float4x4 bones[256];
};

struct Instance {
    column_major float4x4 transform;
    column_major float4x4 world;
    float4 viewDepth;
    float4 tint;
    int4 palette;
};

cbuffer InstanceData : register(b2) {
    Instance instances[256];
};

Buffer<float4> crowdBones : register(t9);
Texture2D spriteColors[8] : register(t10);
Texture2D diffuse : register(t0);
Texture2D portraitMask : register(t1);
Texture2D terrainLight : register(t2);
Texture2D terrainBlocks : register(t3);
Texture2D<float> worldDepth : register(t4);
Texture2D waterReflection : register(t5);
Texture2D waterBackground : register(t6);
Texture2D waterNormalA : register(t7);
Texture2D waterNormalB : register(t8);
SamplerState diffuseSampler : register(s0);
SamplerState clampSampler : register(s1);

float4 crowd_transform(uint column, float4 position) {
    return crowdBones[column] * position.x + crowdBones[column + 1] * position.y +
        crowdBones[column + 2] * position.z + crowdBones[column + 3] * position.w;
}

Fragment vertex_main(Vertex vertex, uint instanceID : SV_InstanceID) {
    Fragment output;
    float4 position = vertex.position;
    float3 normal = vertex.normal;
    uint activeBones = boneCount;
    uint paletteBase = 0;
    float fade = corpseFade;
    if (crowdSkin != 0) {
        int4 palette = instances[instanceID].palette;
        paletteBase = (uint)palette.x;
        activeBones = (uint)palette.y;
        fade = asfloat(palette.z);
    }
    if (activeBones != 0) {
        position = 0;
        normal = 0;
        [unroll]
        for (uint i = 0; i < 3; ++i) {
            uint bone = vertex.bones[i];
            float4 influence = vertex.position;
            float3 n = vertex.normal;
            if (bone < activeBones) {
                if (crowdSkin != 0) {
                    uint column = (paletteBase + bone) * 4;
                    influence = crowd_transform(column, vertex.position);
                    n = crowd_transform(column, float4(vertex.normal, 0)).xyz;
                } else {
                    influence = mul(bones[bone], vertex.position);
                    n = mul(bones[bone], float4(vertex.normal, 0)).xyz;
                }
            }
            position += influence * vertex.weights[i];
            normal += n * vertex.weights[i];
        }
    }
    float4x4 objectToClip = clipFromObject;
    float4x4 objectToWorld = world;
    float4 objectViewDepth = viewDepth;
    float4 instanceTint = float4(1, 1, 1, 1);
    if (useInstances != 0) {
        objectToClip = instances[instanceID].transform;
        objectToWorld = instances[instanceID].world;
        objectViewDepth = instances[instanceID].viewDepth;
        instanceTint = instances[instanceID].tint;
    }
    output.position = mul(objectToClip, position);
    output.uv = vertex.uv + uvOffset;
    output.uv2 = vertex.uv2;
    output.labelDepth = vertex.labelDepth;
    output.textureSlot = vertex.textureSlot;
    output.color = vertex.color * instanceTint;
    output.flatColor = vertex.flatColor;
    output.worldXZ = vertex.position.xz;
    float diffuseFactor = 1.0;
    if (lit != 0) {
        float3 worldNormal = mul(objectToWorld, float4(normal, 0)).xyz;
        float sizeSquared = dot(worldNormal, worldNormal);
        float directional = sizeSquared > 0.0 ? dot(worldNormal * rsqrt(sizeSquared), lightAmbient.xyz) : 0.0;
        diffuseFactor = saturate(lightAmbient.w + max(0.0, directional));
    }
    output.scene = float4(diffuseFactor, dot(objectViewDepth, position), dot(clipPlane, mul(objectToWorld, position)), fade);
    return output;
}

struct ScreenVertex {
    float2 position : POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    float2 label : TEXCOORD3;
    uint textureSlot : TEXCOORD4;
};

Fragment vertex_sprite(ScreenVertex vertex) {
    Fragment output = (Fragment)0;
    float2 clipPosition = 2 * vertex.position / screenSize;
    output.position = float4(clipPosition.x - 1, 1 - clipPosition.y, 0, 1);
    output.uv = vertex.uv;
    output.color = vertex.color;
    output.flatColor = vertex.label.y;
    output.labelDepth = vertex.label.x;
    output.scene.x = 1;
    output.textureSlot = vertex.textureSlot;
    return output;
}

float3 apply_fog(float3 color, float depth) {
    if (fogEnd <= fogStartColor.w) return color;
    float factor = saturate((fogEnd - depth) / (max(fogEnd - fogStartColor.w, 0.000001)));
    return lerp(fogStartColor.xyz, color, factor);
}

float4 sample_sprite(uint slot, float2 uv, float2 dx, float2 dy) {
    switch (slot) {
    case 1: return spriteColors[1].SampleGrad(diffuseSampler, uv, dx, dy);
    case 2: return spriteColors[2].SampleGrad(diffuseSampler, uv, dx, dy);
    case 3: return spriteColors[3].SampleGrad(diffuseSampler, uv, dx, dy);
    case 4: return spriteColors[4].SampleGrad(diffuseSampler, uv, dx, dy);
    case 5: return spriteColors[5].SampleGrad(diffuseSampler, uv, dx, dy);
    case 6: return spriteColors[6].SampleGrad(diffuseSampler, uv, dx, dy);
    case 7: return spriteColors[7].SampleGrad(diffuseSampler, uv, dx, dy);
    default: return spriteColors[0].SampleGrad(diffuseSampler, uv, dx, dy);
    }
}

void clip_model(Fragment fragment) {
    clip(fragment.scene.z);
    if (fragment.scene.w > 0.0) {
        const float thresholds[16] = {0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5};
        uint2 pixel = (uint2)fragment.position.xy & 3;
        float threshold = (thresholds[pixel.y * 4 + pixel.x] + 0.5) / 16.0;
        if (1.0 - fragment.scene.w <= threshold) discard;
    }
}

struct TerrainFragment {
    float4 position : SV_POSITION;
    float2 uv : TEXCOORD0;
    float2 worldXZ : TEXCOORD1;
    float viewZ : TEXCOORD2;
    float mapClip : SV_ClipDistance0;
};

TerrainFragment vertex_terrain(Vertex vertex) {
    TerrainFragment output;
    output.position = mul(clipFromObject, vertex.position);
    output.uv = vertex.uv;
    output.worldXZ = vertex.position.xz;
    output.viewZ = dot(viewDepth, vertex.position);
    output.mapClip = dot(clipPlane, mul(world, vertex.position));
    return output;
}

float3 terrain_color(TerrainFragment fragment) {
    float3 tile = diffuse.Sample(diffuseSampler, fragment.worldXZ / tileSize).rgb;
    if (hasLight != 0) tile *= terrainLight.Sample(clampSampler, fragment.uv).rgb;
    return apply_fog(tile, fragment.viewZ);
}

float4 pixel_terrain_base(TerrainFragment fragment) : SV_TARGET {
    return float4(terrain_color(fragment), 1.0);
}

float4 pixel_terrain_overlay(TerrainFragment fragment) : SV_TARGET {
    if (layerBit != 0) {
        uint width, height;
        terrainBlocks.GetDimensions(width, height);
        int2 block = clamp((int2)(fragment.worldXZ / 32.0), int2(0, 0), int2(width, height) - 1);
        uint bits = (uint)round(terrainBlocks.Load(int3(block, 0)).r * 255.0);
        if ((bits & layerBit) == 0) discard;
    }
    float alpha = portraitMask.Sample(clampSampler, fragment.uv).a;
    clip(alpha - alphaRef);
    return float4(terrain_color(fragment), alpha);
}

float4 draw_pixel(Fragment fragment, bool modelOnly) {
    float2 spriteDX = ddx(fragment.uv), spriteDY = ddy(fragment.uv);
    clip_model(fragment);
    if (!modelOnly && nameDepth != 0 && fragment.labelDepth >= 0.0) {
        float sceneDepth = worldDepth.Load(int3(int2(fragment.position.xy * nameDepthScale), 0));
        if (reverseDepth != 0) sceneDepth = 1.0 - sceneDepth;
        clip(sceneDepth + 0.000001 - fragment.labelDepth);
    }
    float2 uv = tiledDiffuse > 0.0 ? fragment.worldXZ / max(tiledDiffuse, 0.000001) : fragment.uv;
    float4 sampleColor;
    if (!modelOnly && spriteSlots != 0) {
        sampleColor = sample_sprite(fragment.textureSlot, uv, spriteDX, spriteDY);
    } else {
        sampleColor = diffuse.Sample(diffuseSampler, uv);
    }
    if (!modelOnly && shadowMode == 1) {
        if (sampleColor.a <= alphaRef) discard;
        return float4(1, 1, 1, 1);
    }
    if (!modelOnly && shadowMode == 2) {
        if (any(uv < 0) || any(uv > 1)) discard;
        if (lightmapped != 0 && terrainLight.Sample(clampSampler, fragment.uv2).a <= alphaRef) discard;
        float alpha = sampleColor.r * tint.a;
        if (fogEnd > fogStartColor.w) alpha *= saturate((fogEnd - fragment.scene.y) / (fogEnd - fogStartColor.w));
        return float4(0, 0, 0, alpha);
    }
    if (!modelOnly && portrait != 0) {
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
    if (!modelOnly && grayscale != 0) color.rgb = dot(color.rgb, float3(0.299, 0.587, 0.114));
    if (!modelOnly && circle.z > 0) {
        float radius = length(fragment.position.xy - circle.xy);
        color.a *= 1.0 - smoothstep(circle.z - circle.w, circle.z, radius);
    }
    if (lightmapped != 0) color.rgb *= terrainLight.Sample(clampSampler, fragment.uv2).rgb;
    if (replaceAlpha != 0) {
        if (sampleColor.a <= alphaRef) discard;
        color.a = tint.a;
    } else {
        if (color.a <= alphaRef) discard;
    }
    if (!modelOnly && waterReflect > 0.0) {
        float2 screenUV = fragment.position.xy * waterViewport.xy;
        if (waterNormals != 0) {
            float2 base = fragment.worldXZ * (2000.0 / 4096.0);
            float2 n = waterNormalA.Sample(diffuseSampler, base * 0.15 + float2(0, waterTime * 0.045)).xy * 0.65;
            n += waterNormalA.Sample(diffuseSampler, base * 0.17 + float2(0, waterTime * 0.015)).xy * 0.45;
            n += waterNormalB.Sample(diffuseSampler, base * 0.50 + float2(0, waterTime * 0.090)).xy * 0.16;
            n += waterNormalB.Sample(diffuseSampler, base * 0.55 + float2(0, waterTime * 0.030)).xy * 0.14;
            n -= 0.7;
            float divisor = max(fragment.scene.y, 0.1);
            // DXGI render-target coordinates start at the top left.
            float2 reflectedOffset = (n + float2(0, -0.25)) * float2(-0.128, 0.128) / divisor;
            float2 refractedOffset = n * float2(0.07, -0.07) / divisor;
            float3 water;
            if (waterBelow != 0) {
                water = waterReflection.Sample(clampSampler, screenUV + refractedOffset).rgb;
            } else {
                float3 reflected = waterReflection.Sample(clampSampler, screenUV + reflectedOffset).rgb;
                float3 refracted = waterBackground.Sample(clampSampler, screenUV + refractedOffset).rgb;
                water = lerp(lerp(refracted, reflected, 0.5), float3(0.25, 0.62, 0.40), 0.05);
            }
            color.rgb = lerp(color.rgb, water, 0.5);
        } else {
            color.rgb = lerp(color.rgb, waterReflection.Sample(clampSampler, screenUV).rgb, waterReflect);
        }
    }
    color.rgb = apply_fog(color.rgb * fragment.scene.x, fragment.scene.y);
    return color;
}

float4 pixel_main(Fragment fragment) : SV_TARGET {
    return draw_pixel(fragment, false);
}

float4 pixel_model(Fragment fragment) : SV_TARGET {
    return draw_pixel(fragment, true);
}
