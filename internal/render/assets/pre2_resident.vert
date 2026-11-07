#version 450
#extension GL_GOOGLE_include_directive : require
#include "frame.glsl"
#define LOCAL_LIGHT_BINDING 7
#include "local_light.glsl"
layout(set=0,binding=8,std140) uniform FXView {mat4 inverseView;} fxView;
layout(set=0,binding=9,std430) readonly buffer Catalog {uint w[];} cat;
layout(set=0,binding=10,std430) readonly buffer Particles {uint w[];} particles;
layout(set=0,binding=11,std430) readonly buffer Commands {uint w[];} inputData;
layout(set=0,binding=12,std430) readonly buffer Output {uint w[];} outputData;
layout(location=0) out vec2 particleUV;
layout(location=1) out vec4 particleColor;
layout(location=2) out float particleFog;
layout(push_constant) uniform PRE2Push {mat4 projection;uvec4 state;vec4 normalWorld;uvec4 localSlots;} particle;
float f(uint at) {return uintBitsToFloat(inputData.w[at]);}
vec3 transform(uint v,vec3 p,float w) {
    return vec3(f(v+4u),f(v+5u),f(v+6u))*p.x+vec3(f(v+7u),f(v+8u),f(v+9u))*p.y+
        vec3(f(v+10u),f(v+11u),f(v+12u))*p.z+vec3(f(v+13u),f(v+14u),f(v+15u))*w;
}
uint quantized(int base,int delta,float t) {return (floatBitsToUint(float(base)+float(delta)*t+512.0)>>14u)&255u;}
void main() {
    uint visible=particle.state.w, emitter=inputData.w[visible], flags=inputData.w[visible+1u], m=emitter*64u;
    uint quads=((flags&4u)!=0u?1u:0u)+((flags&8u)!=0u?1u:0u), instance=uint(gl_InstanceIndex);
    uint slot=outputData.w[inputData.w[7]+cat.w[m]+instance/quads], at=slot*8u;
    uint corner=uint(gl_VertexIndex);
    bool tail=(flags&4u)==0u || instance%quads==1u;
    vec3 position=uintBitsToFloat(uvec3(particles.w[at],particles.w[at+1u],particles.w[at+2u]));
    vec3 velocity=uintBitsToFloat(uvec3(particles.w[at+4u],particles.w[at+5u],particles.w[at+6u]));
    uint stage=m+8u+particles.w[at+3u]*21u;
    float t=(uintBitsToFloat(particles.w[at+7u])-uintBitsToFloat(cat.w[stage+10u]))*uintBitsToFloat(cat.w[stage+9u]);
    t=t*uintBitsToFloat(0x3f7d70a4u)+uintBitsToFloat(0x3ba3d70au);
    uint color=0u;
    for(uint i=0u;i<4u;i++) {uint shift=24u-i*8u;color|=quantized(int((cat.w[stage+12u]>>shift)&255u),int(cat.w[stage+i]),t)<<shift;}
    vec4 inColor=vec4((color>>16u)&255u,(color>>8u)&255u,color&255u,color>>24u)*(1.0/255.0);
    float scale=uintBitsToFloat(cat.w[stage+18u])+uintBitsToFloat(cat.w[stage+8u])*t;
    float repeat=uintBitsToFloat(cat.w[stage+20u]);float phase=repeat==1.0?t:mod(repeat*t,1.0);
    uint kind=tail?6u:4u, cell=quantized(int(cat.w[stage+kind]),int(cat.w[stage+kind+1u]),phase);
    uint rows=cat.w[m+5u], cols=cat.w[m+6u];
    vec2 uvCorner=vec2(corner/2u,corner%2u);
    particleUV=(vec2(cell&(cols-1u),int(cell)>>findMSB(cols))+uvCorner)/vec2(cols,rows);
    vec3 center=transform(visible,position,1.0), inPosition;
    vec2 signCorner=vec2(uvCorner.x*2.0-1.0,1.0-uvCorner.y*2.0);
    if(tail) {
        vec3 delta=transform(visible,-velocity,0.0)*uintBitsToFloat(cat.w[m+7u]);
        vec2 width=vec2(-delta.y,delta.x)*(scale/sqrt(max(dot(delta.xy,delta.xy),1.0)));
        inPosition=center+(corner>=2u?delta:vec3(0.0))+vec3(width*(corner%2u==0u?1.0:-1.0),0.0);
    } else if((flags&0x400u)!=0u) {
        vec3 y=transform(visible,vec3(velocity.xy,0.0),0.0), x=transform(visible,vec3(velocity.y,-velocity.x,0.0),0.0);
        if(dot(y,y)>=uintBitsToFloat(0x34800000u)) {y=normalize(y);x=normalize(x);}
        inPosition=center+scale*(x*signCorner.x+y*signCorner.y);
    } else inPosition=center+vec3(signCorner*scale,0.0);
    vec3 light=vec3(1.0);
    if((particle.state.y&1u)!=0u && frame.settings.z>=.5) {
        light=frame.unitAmbient.rgb;
        for(int i=0;i<int(frame.settings.y);i++) light+=frame.unitDiffuse[i].rgb*max(dot(particle.normalWorld.xyz,-frame.unitDirection[i].xyz),0.0);
        if(particle.state.z!=0u) light+=localLight((fxView.inverseView*vec4(inPosition,1.0)).xyz,particle.normalWorld.xyz,particle.localSlots,particle.state.z);
    }
    vec3 rgb=inColor.rgb*light;
    for(int i=0;i<3;i++) if(inColor[i]==0.0) rgb[i]=0.0;
    particleColor=vec4(clamp(rgb,0.0,1.0),inColor.a);
    particleFog=(particle.state.y&2u)!=0u?environmentFogDepth(abs(inPosition.z)):1.0;
    gl_Position=particle.projection*vec4(inPosition,1.0);
    if(any(isnan(inPosition)) || any(isinf(inPosition)) || any(isnan(gl_Position)) || any(isinf(gl_Position))) gl_Position=vec4(0.0,0.0,2.0,1.0);
}
