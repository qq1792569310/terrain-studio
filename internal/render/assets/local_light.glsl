// 帧级模型LITE表，与local_light.go逐灯48B同序：xyz位置/方向+w点光标志、diffuse、ambient。
layout(set=0,binding=LOCAL_LIGHT_BINDING,std430) readonly buffer LocalLights { vec4 values[]; } localLights;

// 原D3DLIGHT9：点光Range=10000、A0=1、A1=0、A2=dev+0x370(≈0.0005)，ambient与diffuse同乘衰减；方向光不衰减。
vec3 localLight(vec3 position,vec3 n,uvec4 slots,uint count) {
    vec3 result=vec3(0.0);
    for(uint i=0u;i<count;i++) {
        uint index=(slots[i>>1u]>>(16u*(i&1u)))&0xffffu;
        vec4 source=localLights.values[index*3u];
        vec3 diffuse=localLights.values[index*3u+1u].rgb;
        vec3 ambient=localLights.values[index*3u+2u].rgb;
        vec3 toLight;
        float attenuation=1.0;
        if(source.w>0.5) {
            vec3 delta=source.xyz-position;
            float d=length(delta);
            if(d>10000.0) continue;
            attenuation=1.0/(1.0+uintBitsToFloat(0x3a03126fu)*d*d);
            toLight=d>0.0?delta/d:vec3(0.0);
        } else {
            toLight=-source.xyz;
        }
        result+=attenuation*(ambient+diffuse*max(dot(n,toLight),0.0));
    }
    return result;
}

// 崖坡与水面push只带一个word（render.chunkLightWord）：低16位为chunk灯序行的vec4序，
// 行内8个16位灯序与地表push同格式；高16位为灯数，0为无灯。
vec3 chunkLocalLight(vec3 position,vec3 n,uint word) {
    if(word==0u) return vec3(0.0);
    return localLight(position,n,floatBitsToUint(localLights.values[word&0xffffu]),word>>16u);
}
