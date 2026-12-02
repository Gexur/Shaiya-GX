#version 450 core
#ifdef GX_VULKAN
#include "scene_uniforms.glsl"
#define VARYING(slot) layout(location = slot)
#define boneCount gx.waterFlags.w
#define actorOpacity gx.color.a
#else
#define VARYING(slot)
#endif
layout(location=0) in vec3 pos;
layout(location=1) in vec3 nrm;
layout(location=2) in vec2 uv;
layout(location=3) in vec3 weights;
layout(location=4) in uvec3 boneIndices;
#if defined(GX_SKIN_CROWD) || defined(SKIN_CROWD)
struct CrowdInstance { mat4 model; mat4 modelView; mat4 modelViewProj; ivec4 palette; };
#endif
#ifdef GX_SKIN_CROWD
layout(set=1, binding=0, std430) readonly buffer CrowdInstances { CrowdInstance instances[]; };
layout(set=1, binding=1, std430) readonly buffer CrowdPalettes { mat4 crowdBones[]; };
#elif defined(GX_VULKAN)
layout(set=0, binding=9, std140) uniform BonePalette { mat4 bones[256]; };
#else
layout(std140, binding=0) uniform BonePalette { mat4 bones[256]; };
uniform int boneCount;
#endif
#ifdef GX_SKIN_CROWD
mat4 skinBone(int i, int base) { return crowdBones[base+i]; }
#elif defined(GX_GL33_CROWD)
uniform isampler2D crowdInstances;
uniform sampler2D crowdPalette;
uniform int crowdBase;
ivec2 crowdTexel(int i) { return ivec2(i&1023, i>>10); }
mat4 instanceMatrix(int first) {
	return mat4(intBitsToFloat(texelFetch(crowdInstances,crowdTexel(first),0)),
	            intBitsToFloat(texelFetch(crowdInstances,crowdTexel(first+1),0)),
	            intBitsToFloat(texelFetch(crowdInstances,crowdTexel(first+2),0)),
	            intBitsToFloat(texelFetch(crowdInstances,crowdTexel(first+3),0)));
}
mat4 skinBone(int i, int base) {
	if (crowdBase == 0) return bones[i];
	int first = (base+i)*4;
	return mat4(texelFetch(crowdPalette,crowdTexel(first),0),
	            texelFetch(crowdPalette,crowdTexel(first+1),0),
	            texelFetch(crowdPalette,crowdTexel(first+2),0),
	            texelFetch(crowdPalette,crowdTexel(first+3),0));
}
#elif defined(SKIN_CROWD)
layout(std430, binding=4) readonly buffer CrowdInstances { CrowdInstance instances[]; };
layout(std430, binding=5) readonly buffer CrowdPalettes { mat4 crowdBones[]; };
#ifdef SKIN_INDIRECT
struct SkinMaterial { uvec2 handle; float alphaRef; float ambient; };
layout(std430, binding=6) readonly buffer CrowdMaterials { SkinMaterial materials[]; };
uniform int drawOffset;
flat out uvec2 vSkinTexture;
flat out float vSkinAlphaRef;
mat4 skinBone(int i, int base) { return crowdBones[base+i]; }
#else
uniform int crowdBase;
mat4 skinBone(int i, int base) {
	return crowdBase == 0 ? bones[i] : crowdBones[base+i];
}
#endif
#else
mat4 skinBone(int i, int base) { return bones[i]; }
#endif
#ifndef GX_VULKAN
uniform mat4 world;
uniform mat4 worldViewProj;
uniform mat4 worldView;
uniform vec4 clipPlane;
uniform vec3 lightDir;
uniform float ambient;
uniform float actorOpacity;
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
#ifdef GX_VULKAN
// Keep skinned clip coordinates on the reference renderer's arithmetic path.
precise gl_Position;
#endif
#ifdef GX_SKIN_BATCH
layout(location=7) flat out int vSkinSlot;
layout(location=8) flat out float vSkinAlphaRef;
#endif
void main() {
	vec4 p = vec4(pos, 1.0);
	vec3 n = nrm;
	float materialAmbient = ambient;
	#ifdef GX_SKIN_CROWD
	CrowdInstance instance = instances[gl_InstanceIndex];
	int count = instance.palette.y;
	int base = instance.palette.x;
	float instanceFade = intBitsToFloat(instance.palette.z);
	mat4 model = instance.model, mv = instance.modelView, mvp = instance.modelViewProj;
	#ifdef GX_SKIN_BATCH
	vSkinSlot = instance.palette.w & 15;
	int column = vSkinSlot / 4, row = vSkinSlot % 4;
	vSkinAlphaRef = gx.projector[column][row];
	materialAmbient = (instance.palette.w & 16) != 0 ? 1.0 : ambient;
	#endif
	#else
	int count = boneCount;
	int base = 0;
	float instanceFade = 0.0;
	mat4 model = world, mv = worldView, mvp = worldViewProj;
	#ifdef GX_GL33_CROWD
	if (crowdBase != 0) {
		int placement = (crowdBase-1+gl_InstanceID)*13;
		ivec4 palette = texelFetch(crowdInstances,crowdTexel(placement+12),0);
		count = palette.y;
		base = palette.x;
		instanceFade = intBitsToFloat(palette.z);
		model = instanceMatrix(placement);
		mv = instanceMatrix(placement+4);
		mvp = instanceMatrix(placement+8);
	}
	#endif
	#ifdef SKIN_CROWD
	#ifdef SKIN_INDIRECT
	SkinMaterial material = materials[drawOffset+gl_DrawIDARB];
	vSkinTexture = material.handle;
	vSkinAlphaRef = material.alphaRef;
	materialAmbient = material.ambient;
	{
		CrowdInstance instance = instances[gl_BaseInstanceARB+gl_InstanceID];
	#else
	if (crowdBase != 0) {
		CrowdInstance instance = instances[crowdBase-1+gl_InstanceID];
	#endif
		count = instance.palette.y;
		base = instance.palette.x;
		instanceFade = intBitsToFloat(instance.palette.z);
		model = instance.model;
		mv = instance.modelView;
		mvp = instance.modelViewProj;
	}
	#endif
	#endif
	vEffectColor = vec4(instanceFade, 1.0, 1.0, actorOpacity);
	if (count > 0) {
		p = vec4(0.0); n = vec3(0.0);
		for (int i = 0; i < 3; i++) {
			float weight = weights[i];
			if (weight > 0.0) {
				mat4 bone = skinBone(clamp(int(boneIndices[i]), 0, count-1), base);
				p += weight * (bone * vec4(pos, 1.0));
				n += weight * (bone * vec4(nrm, 0.0)).xyz;
			}
		}
	}
	vec4 local = vec4(p.xyz, 1.0);
	gl_Position = mvp * local;
#ifdef GX_VULKAN
	vProjection = vec4(0);
#endif
#ifdef GX_FRAGMENT_CLIP
	vClipDistance = dot(model * local, clipPlane);
#else
	gl_ClipDistance[0] = dot(model * local, clipPlane);
#endif
	vDepth = (mv * local).z;
	vUV = uv; vUV2 = vec2(0.0);
	n = normalize((model * vec4(n, 0.0)).xyz);
	vDiffuse = clamp(materialAmbient + max(0.0, dot(n, -normalize(lightDir))), 0.0, 1.0);
}
