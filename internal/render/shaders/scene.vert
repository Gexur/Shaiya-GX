#version 450 core
#ifdef GX_VULKAN
#include "scene_uniforms.glsl"
#define VARYING(slot) layout(location = slot)
#else
#define VARYING(location)
#endif
#ifdef GX_CLOTH_INSTANCED
layout(location=0) in uint cloakPositionOffset;
#else
layout(location=0) in vec3 pos;
#endif
#ifdef GX_CLOTH_BATCH
layout(location=1) in uint instanceTexture;
const vec3 nrm = vec3(0.0, 1.0, 0.0);
#elif defined(GX_EFFECT_PACKED_KEYS)
layout(location=1) in vec4 instancePose;
const vec3 nrm = vec3(0.0, 1.0, 0.0);
#else
layout(location=1) in vec3 nrm;
#endif
layout(location=2) in vec2 uv;
layout(location=3) in vec2 uv2;
#ifndef GX_VULKAN
layout(location=4) in mat4 instanceWorld;
layout(location=8) in mat4 instanceWorldView;
layout(location=12) in mat4 instanceWorldViewProj;
#endif
#ifdef GX_GL33_CLOTH
uniform sampler2D clothPositionAtlas;
uniform isampler2D clothPlacementAtlas;
uniform int clothBase;
uniform sampler2D instanceColorAtlas;
uniform sampler2D effectKeyAtlas;
uniform sampler2D effectPoseAtlas;
uniform int effectPoseOffset;
uniform int instanceColorOffset;
ivec2 clothTexel(int i) { return ivec2(i&1023, i>>10); }
ivec4 clothPlacement(int i) { return texelFetch(clothPlacementAtlas,clothTexel(i),0); }
mat4 clothMatrix(int i) {
	return mat4(intBitsToFloat(clothPlacement(i)), intBitsToFloat(clothPlacement(i+1)),
	            intBitsToFloat(clothPlacement(i+2)), intBitsToFloat(clothPlacement(i+3)));
}
#endif
#ifdef SCENE_STORAGE
layout(std430, binding=3) readonly buffer EffectColors { vec4 colors[]; };
struct EffectKey { vec4 position; vec4 uv; };
layout(std430, binding=5) readonly buffer EffectKeyframes { EffectKey effectKeys[]; };
struct ClothPlacement { mat4 world; mat4 view; mat4 projection; ivec4 offsets; };
layout(std430, binding=6) readonly buffer ClothPositions { vec4 clothPositions[]; };
layout(std430, binding=7) readonly buffer ClothPlacements { ClothPlacement clothPlacements[]; };
uniform int clothBase;
uniform int instanceColorOffset;
uniform int effectPoseOffset;
#endif
#ifndef GX_VULKAN
uniform int instanced;
uniform mat4 world;
uniform mat4 worldViewProj;
uniform mat4 worldView;
uniform vec4 clipPlane;
uniform vec3 lightDir;   // raw direction the light travels
uniform float ambient;
uniform int lit;
#endif
VARYING(0) out vec2 vUV;
VARYING(1) out vec2 vUV2;
VARYING(2) out float vDiffuse;
VARYING(3) out float vDepth;
VARYING(4) out vec4 vEffectColor;
#ifdef GX_VULKAN
VARYING(5) out vec4 vProjection;
#endif
#ifdef GX_FRAGMENT_CLIP
VARYING(6) out float vClipDistance;
#endif
#ifdef GX_INSTANCE_COLOR
layout(location=16) in vec4 instanceColor;
layout(location=7) flat out vec4 vInstanceColor;
#endif
#if defined(GX_EFFECT_KEYS) || defined(GX_EFFECT_PACKED_KEYS)
struct EffectKey { vec4 position; vec4 uv; };
#ifdef GX_EFFECT_PACKED_KEYS
layout(set=2,binding=0,std430) readonly buffer EffectKeyframes { EffectKey effectKeys[]; };
#else
layout(set=1,binding=0,std430) readonly buffer EffectKeyframes { EffectKey effectKeys[]; };
layout(location=17) in vec4 instancePose;
#endif
#endif
#ifdef GX_CLOTH_INSTANCED
layout(set=0,binding=10,std430) readonly buffer CloakPositions { vec4 cloakPositions[]; };
#endif
#ifdef GX_EFFECT_BATCH
layout(location=17) in uint instanceTexture;
#endif
#ifdef GX_EQUIPMENT_BATCH
layout(location=16) in uint instanceTexture;
layout(location=7) flat out float vEquipmentAlpha;
#endif
#if defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH) || defined(GX_EQUIPMENT_BATCH)
layout(location=8) flat out uint vEffectTexture;
#endif
#ifdef GX_TERRAIN_OVERLAY
layout(location=7) flat out int vTerrainOverlay;
#endif
void main() {
#ifdef GX_EQUIPMENT_BATCH
 vEffectTexture = instanceTexture & 15u;
 vEquipmentAlpha = (instanceTexture & 16u) != 0u ? 0.5 : -1.0;
#elif defined(GX_EFFECT_BATCH) || defined(GX_CLOTH_BATCH)
 vEffectTexture = instanceTexture;
#endif
#ifdef GX_TERRAIN_OVERLAY
 vTerrainOverlay = gl_InstanceIndex;
#endif
	#ifdef GX_CLOTH_INSTANCED
	vec4 local = vec4(cloakPositions[cloakPositionOffset + uint(gl_VertexIndex)].xyz, 1.0);
#else
	vec4 local = vec4(pos, 1.0);
#endif
	vUV = uv; vUV2 = uv2;
	#if defined(GX_EFFECT_KEYS) || defined(GX_EFFECT_PACKED_KEYS)
	#ifdef GX_EFFECT_PACKED_KEYS
	if (instancePose.w != 0.0) {
	#endif
	EffectKey keyA = effectKeys[int(instancePose.x) + gl_VertexIndex];
	EffectKey keyB = effectKeys[int(instancePose.y) + gl_VertexIndex];
	precise vec3 position = keyA.position.xyz + (keyB.position.xyz - keyA.position.xyz) * instancePose.z;
	precise vec2 texCoord = keyA.uv.xy + (keyB.uv.xy - keyA.uv.xy) * instancePose.z;
	local = vec4(position, 1.0);
	vUV = texCoord;
	#ifdef GX_EFFECT_PACKED_KEYS
	}
	#endif
	#endif
	#ifdef GX_GL33_CLOTH
	if (effectPoseOffset != 0) {
		vec4 pose = texelFetch(effectPoseAtlas, clothTexel(effectPoseOffset-1+gl_InstanceID), 0);
		int a = 2 * (int(pose.x) + gl_VertexID);
		int b = 2 * (int(pose.y) + gl_VertexID);
		vec3 pa = texelFetch(effectKeyAtlas, clothTexel(a), 0).xyz;
		vec3 pb = texelFetch(effectKeyAtlas, clothTexel(b), 0).xyz;
		vec2 ua = texelFetch(effectKeyAtlas, clothTexel(a+1), 0).xy;
		vec2 ub = texelFetch(effectKeyAtlas, clothTexel(b+1), 0).xy;
		local = vec4(pa + (pb-pa)*pose.z, 1.0);
		vUV = ua + (ub-ua)*pose.z;
	}
	#endif
	#ifdef SCENE_STORAGE
	if (effectPoseOffset != 0) {
		vec4 pose = colors[effectPoseOffset + gl_InstanceID];
		EffectKey a = effectKeys[int(pose.x) + gl_VertexID];
		EffectKey b = effectKeys[int(pose.y) + gl_VertexID];
		precise vec3 p = a.position.xyz + (b.position.xyz - a.position.xyz) * pose.z;
		precise vec2 u = a.uv.xy + (b.uv.xy - a.uv.xy) * pose.z;
		local = vec4(p, 1.0);
		vUV = u;
	}
	#endif
#ifndef GX_VULKAN
	mat4 wm = instanced != 0 ? instanceWorld : world;
	mat4 mv = instanced != 0 ? instanceWorldView : worldView;
	mat4 mvp = instanced != 0 ? instanceWorldViewProj : worldViewProj;
#else
	mat4 wm = world;
	mat4 mv = worldView;
	mat4 mvp = worldViewProj;
#endif
	vEffectColor = vec4(1.0);
	#ifdef GX_GL33_CLOTH
	if (instanceColorOffset != 0)
		vEffectColor = texelFetch(instanceColorAtlas, clothTexel(instanceColorOffset-1+gl_InstanceID), 0);
	if (clothBase != 0) {
		int placement = (clothBase-1+gl_InstanceID)*13;
		int first = clothPlacement(placement+12).x;
		local = vec4(texelFetch(clothPositionAtlas,clothTexel(first+gl_VertexID),0).xyz,1.0);
		wm = clothMatrix(placement);
		mv = clothMatrix(placement+4);
		mvp = clothMatrix(placement+8);
	}
	#endif
	#ifdef SCENE_STORAGE
	if (clothBase != 0) {
		ClothPlacement cloth = clothPlacements[clothBase-1+gl_InstanceID];
		local = vec4(clothPositions[cloth.offsets.x+gl_VertexID].xyz, 1.0);
		wm = cloth.world;
		mv = cloth.view;
		mvp = cloth.projection;
	}
	if (instanceColorOffset != 0) vEffectColor = colors[instanceColorOffset + gl_InstanceID];
	#endif
	gl_Position = mvp * local;
#ifdef GX_VULKAN
	vProjection = gx.projector * local;
	if (mode == 13) vEffectColor = vec4(nrm, uv.x);
#endif
#ifdef GX_INSTANCE_COLOR
	vInstanceColor = instanceColor;
#endif
#ifdef GX_FRAGMENT_CLIP
	vClipDistance = dot(wm * local, clipPlane);
#else
	gl_ClipDistance[0] = dot(wm * local, clipPlane);
#endif
	vDepth = (mv * local).z;
	vec3 n = normalize((wm * vec4(nrm, 0.0)).xyz);
	vDiffuse = lit == 1 ? clamp(ambient + max(0.0, dot(n, -normalize(lightDir))), 0.0, 1.0) : 1.0;
}
