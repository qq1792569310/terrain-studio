// 与lighting.go的672字节std140正文同序；shader不推进任何时钟。
layout(set=0,binding=0,std140) uniform Frame {
    mat4 vp;
    vec4 viewDepth;
    vec4 terrainAmbient;
    vec4 unitAmbient;
    vec4 terrainDirection[8];
    vec4 terrainDiffuse[8];
    vec4 unitDirection[8];
    vec4 unitDiffuse[8];
    vec4 settings;
    vec4 fogColor;
    vec4 fogParams;
} frame;

vec3 dncLight(vec3 n, bool unitSlot, bool unlit) {
    if(unlit || frame.settings.z<0.5) return vec3(1.0);
    vec3 result=unitSlot?frame.unitAmbient.rgb:frame.terrainAmbient.rgb;
    int count=int(unitSlot?frame.settings.y:frame.settings.x);
    for(int i=0;i<count;i++) {
        vec3 direction=unitSlot?frame.unitDirection[i].xyz:frame.terrainDirection[i].xyz;
        vec3 diffuse=unitSlot?frame.unitDiffuse[i].rgb:frame.terrainDiffuse[i].rgb;
        result+=diffuse*max(dot(n,-direction),0.0);
    }
    return clamp(result,0.0,1.0);
}

float environmentFogDepth(float depth) {
    int mode=int(frame.settings.w);
    if(mode==1) return clamp((frame.fogParams.y-depth)/(frame.fogParams.y-frame.fogParams.x),0.0,1.0);
    if(mode==2) return clamp(exp(-frame.fogParams.z*depth),0.0,1.0);
    if(mode==3) {float d=frame.fogParams.z*depth;return clamp(exp(-d*d),0.0,1.0);}
    return 1.0;
}

float environmentFog(vec3 worldPosition) {
    return environmentFogDepth(abs(dot(frame.viewDepth,vec4(worldPosition,1.0))));
}

// 同一帧已解析投影：0为顶点，1为片元W，2为片元设备Z。
float environmentFragmentFog(float vertexFog, float fragmentZ, float fragmentRHW, bool enabled) {
    if(!enabled || int(frame.settings.w)==0) return 1.0;
    int selector=int(frame.fogParams.w);
    if(selector==0) return vertexFog;
    return environmentFogDepth(selector==1?1.0/fragmentRHW:fragmentZ);
}
