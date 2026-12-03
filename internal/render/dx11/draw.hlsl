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

struct StaticVertex {
    float3 position : POSITION;
    float3 normal : NORMAL;
    float2 uv : TEXCOORD0;
    float2 uv2 : TEXCOORD2;
};

Vertex expand_static_vertex(StaticVertex input) {
    Vertex vertex = (Vertex)0;
    vertex.position = float4(input.position, 1);
    vertex.normal = input.normal;
    vertex.uv = input.uv;
    vertex.uv2 = input.uv2;
    vertex.color = 1;
    return vertex;
}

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
    uint mapMaxIndices;
    float4 waterViewport;
    float waterReflect;
    float waterTime;
    uint waterNormals;
    uint waterBelow;
    float2 screenSize;
    uint mapBatch;
    uint terrainLayers;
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

Buffer<float4> crowdData : register(t9);
Texture2D spriteColors[8] : register(t10);
Texture2D mapColors[16] : register(t32);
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
SamplerState mapLinearClamp : register(s2);
SamplerState mapLinearWrap : register(s3);
SamplerState mapPointClamp : register(s4);
SamplerState mapPointWrap : register(s5);

Fragment vertex_model(Vertex vertex, Instance instance, bool crowd, bool instanced) {
    Fragment output;
    float4 position = vertex.position;
    float3 normal = vertex.normal;
    uint activeBones = boneCount;
    uint paletteBase = 0;
    float fade = corpseFade;
    if (crowd) {
        int4 palette = instance.palette;
        paletteBase = (uint)palette.x;
        activeBones = (uint)palette.y;
        fade = asfloat(palette.z);
    }
    if (activeBones != 0) {
        position = 0;
        normal = 0;
        [unroll]
        for (uint i = 0; i < 3; ++i) {
            float weight = vertex.weights[i];
            if (weight == 0) continue;
            uint bone = vertex.bones[i];
            float4 influence = vertex.position;
            float3 n = vertex.normal;
            if (bone < activeBones) {
                if (crowd) {
                    uint column = (paletteBase + bone) * 4;
                    float4 x = crowdData[column], y = crowdData[column + 1], z = crowdData[column + 2];
                    influence = x * vertex.position.x + y * vertex.position.y +
                        z * vertex.position.z + crowdData[column + 3] * vertex.position.w;
                    n = (x * vertex.normal.x + y * vertex.normal.y + z * vertex.normal.z).xyz;
                } else {
                    influence = mul(bones[bone], vertex.position);
                    n = mul(bones[bone], float4(vertex.normal, 0)).xyz;
                }
            }
            position += influence * weight;
            normal += n * weight;
        }
    }
    float4x4 objectToClip = clipFromObject;
    float4x4 objectToWorld = world;
    float4 objectViewDepth = viewDepth;
    float4 instanceTint = float4(1, 1, 1, 1);
    if (instanced) {
        objectToClip = instance.transform;
        objectToWorld = instance.world;
        objectViewDepth = instance.viewDepth;
        instanceTint = instance.tint;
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

Fragment vertex_main(Vertex vertex, uint instanceID : SV_InstanceID) {
    Instance instance = (Instance)0;
    if (useInstances != 0) instance = instances[instanceID];
    return vertex_model(vertex, instance, false, useInstances != 0);
}

Fragment vertex_crowd(Vertex vertex, uint instanceID : SV_InstanceID) {
    return vertex_model(vertex, instances[instanceID], true, true);
}

Buffer<uint4> mapPlacements : register(t17);
Buffer<float4> mapVertices : register(t18);
RWBuffer<uint> mapIndices : register(u0);

// GXDX11Instance stores two column-major matrices and three vectors.
static const uint mapPlacementStride = 11;
static const uint mapVertexBits = 20;

Instance read_map_placement(uint placement) {
    uint base = placement * mapPlacementStride;
    Instance instance;
    instance.transform = transpose(float4x4(
        asfloat(mapPlacements[base]), asfloat(mapPlacements[base + 1]),
        asfloat(mapPlacements[base + 2]), asfloat(mapPlacements[base + 3])));
    instance.world = transpose(float4x4(
        asfloat(mapPlacements[base + 4]), asfloat(mapPlacements[base + 5]),
        asfloat(mapPlacements[base + 6]), asfloat(mapPlacements[base + 7])));
    instance.viewDepth = asfloat(mapPlacements[base + 8]);
    instance.tint = asfloat(mapPlacements[base + 9]);
    instance.palette = asint(mapPlacements[base + 10]);
    return instance;
}

[numthreads(64, 1, 1)]
void compact_map(uint3 dispatchID : SV_DispatchThreadID) {
    uint placement = dispatchID.y, indexInMesh = dispatchID.x;
    uint base = placement * mapPlacementStride;
    float4 span;
    uint topology;
    if (mapBatch == 3) {
        span = asfloat(mapPlacements[base + 9]);
        topology = mapPlacements[base + 10].w;
    } else {
        span = instances[placement].tint;
        topology = instances[placement].palette.w;
    }
    if (indexInMesh >= uint(span.y)) return;
    topology &= (1u << mapVertexBits) - 1;
    uint4 packed = uint4(mapVertices[topology * 2 + indexInMesh / 4]);
    mapIndices[uint(span.z) + indexInMesh] = (placement << mapVertexBits) | packed[indexInMesh & 3];
}

Fragment vertex_packed(uint encoded, bool skinning, bool effects, bool cloth) {
    uint shift = mapBatch >= 2 ? mapVertexBits : 24;
    uint placement = encoded >> shift;
    Instance instance;
    if (mapBatch == 3) instance = read_map_placement(placement);
    else instance = instances[placement];
    uint vertexIndex = encoded & ((1u << shift) - 1);
    if (skinning || cloth) {
        uint first = uint(instance.tint.w) * 2 + vertexIndex * (cloth ? 2 : 4);
        float4 pos = mapVertices[first], norm = mapVertices[first + 1];
        Vertex vertex = (Vertex)0;
        vertex.position = cloth ? crowdData[instance.palette.x + vertexIndex] : float4(pos.xyz, 1);
        vertex.normal = norm.xyz;
        vertex.uv = float2(pos.w, norm.w);
        vertex.color = 1;
        if (skinning) {
            float4 influence = mapVertices[first + 2], bones = mapVertices[first + 3];
            vertex.weights = influence.xyz;
            vertex.bones = uint3(influence.w, bones.x, bones.y);
        }
        Fragment skin = vertex_model(vertex, instance, skinning, true);
        skin.color = 1;
        skin.textureSlot = uint(instance.palette.w) >> mapVertexBits;
        skin.flatColor = instance.tint.x;
        return skin;
    }
    uint index = (uint(instance.palette.x) + vertexIndex) * 2;
    float4 pos = mapVertices[index];
    float4 norm = mapVertices[index + 1];
    float4 position = float4(pos.xyz, 1);
    Fragment output = (Fragment)0;
    output.position = mul(instance.transform, position);
    output.uv = float2(pos.w, norm.w);
    output.color = effects ? instance.viewDepth : float4(1, 1, 1, 1);
    output.textureSlot = uint(instance.palette.y);
    output.labelDepth = float(instance.palette.z);
    output.flatColor = instance.tint.x;
    float light = 1;
    if ((instance.palette.z & 1) != 0) {
        float3 worldNormal = mul(instance.world, float4(norm.xyz, 0)).xyz;
        float sizeSquared = dot(worldNormal, worldNormal);
        float directional = sizeSquared > 0.0 ? dot(worldNormal * rsqrt(sizeSquared), lightAmbient.xyz) : 0.0;
        light = saturate(lightAmbient.w + max(0.0, directional));
    }
    output.scene = float4(light, dot(instance.viewDepth, position), dot(clipPlane, mul(instance.world, position)), 0);
    return output;
}

Fragment vertex_map(uint encoded : SV_VertexID) {
    return vertex_packed(encoded, false, false, false);
}

Fragment vertex_map_effect(uint encoded : SV_VertexID) {
    return vertex_packed(encoded, false, true, false);
}

Fragment vertex_map_skin(uint encoded : SV_VertexID) {
    return vertex_packed(encoded, true, false, false);
}

Fragment vertex_map_cloth(uint encoded : SV_VertexID) {
    return vertex_packed(encoded, false, false, true);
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

float4 sample_map_material(Texture2D image, uint mode, float2 uv, float2 dx, float2 dy) {
    switch (mode) {
    case 1: return image.SampleGrad(mapLinearWrap, uv, dx, dy);
    case 2: return image.SampleGrad(mapPointClamp, uv, dx, dy);
    case 3: return image.SampleGrad(mapPointWrap, uv, dx, dy);
    default: return image.SampleGrad(mapLinearClamp, uv, dx, dy);
    }
}

void clip_model(Fragment fragment);

float4 pixel_packed(Fragment fragment, bool front, bool skinning, bool effects) {
    float2 uv = fragment.uv, dx = ddx(uv), dy = ddy(uv);
    clip(fragment.scene.z);
    uint flags = uint(fragment.labelDepth);
    if (!front && ((flags & 2) != 0 || skinning && (fragment.textureSlot & 16) != 0)) discard;
    uint slot = fragment.textureSlot & 15;
    uint mode = skinning ? 0 : fragment.textureSlot >> 4;
    float4 color;
    switch (slot) {
    case 1: color = sample_map_material(mapColors[1], mode, uv, dx, dy); break;
    case 2: color = sample_map_material(mapColors[2], mode, uv, dx, dy); break;
    case 3: color = sample_map_material(mapColors[3], mode, uv, dx, dy); break;
    case 4: color = sample_map_material(mapColors[4], mode, uv, dx, dy); break;
    case 5: color = sample_map_material(mapColors[5], mode, uv, dx, dy); break;
    case 6: color = sample_map_material(mapColors[6], mode, uv, dx, dy); break;
    case 7: color = sample_map_material(mapColors[7], mode, uv, dx, dy); break;
    case 8: color = sample_map_material(mapColors[8], mode, uv, dx, dy); break;
    case 9: color = sample_map_material(mapColors[9], mode, uv, dx, dy); break;
    case 10: color = sample_map_material(mapColors[10], mode, uv, dx, dy); break;
    case 11: color = sample_map_material(mapColors[11], mode, uv, dx, dy); break;
    case 12: color = sample_map_material(mapColors[12], mode, uv, dx, dy); break;
    case 13: color = sample_map_material(mapColors[13], mode, uv, dx, dy); break;
    case 14: color = sample_map_material(mapColors[14], mode, uv, dx, dy); break;
    case 15: color = sample_map_material(mapColors[15], mode, uv, dx, dy); break;
    default: color = sample_map_material(mapColors[0], mode, uv, dx, dy); break;
    }
    if (skinning) {
        clip_model(fragment);
        if (color.a <= fragment.flatColor) discard;
        float light = (fragment.textureSlot & 32) != 0 ? 1 : fragment.scene.x;
        return float4(apply_fog(color.rgb * light, fragment.scene.y), 1);
    }
    if (effects) {
        color *= fragment.color;
        if (color.a <= -1.0) discard;
        return color;
    }
    if (mapBatch >= 2 && color.a <= fragment.flatColor) discard;
    color.rgb *= fragment.scene.x;
    if ((flags & 1) != 0) color.rgb = apply_fog(color.rgb, fragment.scene.y);
    return color;
}

float4 pixel_map(Fragment fragment, bool front : SV_IsFrontFace) : SV_TARGET {
    return pixel_packed(fragment, front, false, false);
}

float4 pixel_map_effect(Fragment fragment, bool front : SV_IsFrontFace) : SV_TARGET {
    return pixel_packed(fragment, front, false, true);
}

float4 pixel_map_skin(Fragment fragment, bool front : SV_IsFrontFace) : SV_TARGET {
    return pixel_packed(fragment, front, true, false);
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
    nointerpolation uint overlaySlot : TEXCOORD3;
    nointerpolation uint overlayBit : TEXCOORD4;
    nointerpolation float overlayTileSize : TEXCOORD5;
};

TerrainFragment vertex_terrain(Vertex vertex, uint instanceID : SV_InstanceID) {
    TerrainFragment output;
    output.position = mul(clipFromObject, vertex.position);
    output.uv = vertex.uv;
    output.worldXZ = vertex.position.xz;
    output.viewZ = dot(viewDepth, vertex.position);
    output.mapClip = dot(clipPlane, mul(world, vertex.position));
    output.overlaySlot = instanceID;
    output.overlayBit = terrainLayers != 0 ? uint(instances[instanceID].palette.x) : layerBit;
    output.overlayTileSize = terrainLayers != 0 ? instances[instanceID].viewDepth.x : tileSize;
    return output;
}

Fragment vertex_static(StaticVertex vertex, uint instanceID : SV_InstanceID) {
    return vertex_main(expand_static_vertex(vertex), instanceID);
}

Fragment vertex_cloth(StaticVertex source, uint instanceID : SV_InstanceID, uint vertexID : SV_VertexID) {
    Vertex vertex = expand_static_vertex(source);
    vertex.position = crowdData[instances[instanceID].palette.x + vertexID];
    return vertex_model(vertex, instances[instanceID], false, true);
}

TerrainFragment vertex_static_terrain(StaticVertex vertex, uint instanceID : SV_InstanceID) {
    return vertex_terrain(expand_static_vertex(vertex), instanceID);
}

float3 terrain_color(TerrainFragment fragment) {
    float3 tile = diffuse.Sample(diffuseSampler, fragment.worldXZ / tileSize).rgb;
    if (hasLight != 0) tile *= terrainLight.Sample(clampSampler, fragment.uv).rgb;
    return apply_fog(tile, fragment.viewZ);
}

float4 pixel_terrain_base(TerrainFragment fragment) : SV_TARGET {
    return float4(terrain_color(fragment), 1.0);
}

Texture2D terrainMasks[7] : register(t19);

float sample_terrain_mask(TerrainFragment fragment, float2 dx, float2 dy) {
    switch (fragment.overlaySlot) {
    case 1: return terrainMasks[1].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    case 2: return terrainMasks[2].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    case 3: return terrainMasks[3].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    case 4: return terrainMasks[4].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    case 5: return terrainMasks[5].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    case 6: return terrainMasks[6].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    default: return terrainMasks[0].SampleGrad(clampSampler, fragment.uv, dx, dy).a;
    }
}

float4 pixel_terrain_overlay(TerrainFragment fragment) : SV_TARGET {
    float2 maskDX = ddx(fragment.uv), maskDY = ddy(fragment.uv);
    float2 uv = fragment.worldXZ / fragment.overlayTileSize;
    float2 tileDX = ddx(uv), tileDY = ddy(uv);
    if (fragment.overlayBit != 0) {
        uint width, height;
        terrainBlocks.GetDimensions(width, height);
        int2 block = clamp((int2)(fragment.worldXZ / 32.0), int2(0, 0), int2(width, height) - 1);
        uint bits = (uint)round(terrainBlocks.Load(int3(block, 0)).r * 255.0);
        if ((bits & fragment.overlayBit) == 0) discard;
    }
    float alpha = terrainLayers != 0 ? sample_terrain_mask(fragment, maskDX, maskDY) : portraitMask.Sample(clampSampler, fragment.uv).a;
    clip(alpha - alphaRef);
    if (terrainLayers == 0) return float4(terrain_color(fragment), alpha);
    float3 color = sample_sprite(fragment.overlaySlot, uv, tileDX, tileDY).rgb;
    if (hasLight != 0) color *= terrainLight.Sample(clampSampler, fragment.uv).rgb;
    return float4(apply_fog(color, fragment.viewZ), alpha);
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
