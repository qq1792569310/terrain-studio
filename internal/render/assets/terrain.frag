#version 450
layout(set=0,binding=1) uniform sampler2D texture0;
layout(set=0,binding=2) uniform sampler2D texture1;
layout(set=0,binding=3) uniform sampler2D texture2;
layout(set=0,binding=4) uniform sampler2D texture3;
layout(location=0) in vec2 uv0;
layout(location=1) in vec4 uv12;
layout(location=2) in vec2 uv3;
layout(location=3) flat in uint mask;
layout(location=4) in vec3 normal;
layout(location=0) out vec4 outputColor;
void main() {
    vec4 samples[4]=vec4[](texture(texture0,uv0),texture(texture1,uv12.xy),texture(texture2,uv12.zw),texture(texture3,uv3));
    vec3 rgb=vec3(0.0);float coverage=0.0;bool first=true;
    for(uint i=0u;i<4u;i++) {
        if((mask&(1u<<i))==0u)continue;
        vec4 pixel=samples[i];float alpha=pixel.a;
        if(first && (mask&16u)==0u)alpha=1.0;
        first=false;
        rgb=pixel.rgb*alpha+rgb*(1.0-alpha);
        coverage=alpha+coverage*(1.0-alpha);
    }
    if(coverage<=0.0)discard;
    float lighting=0.65+0.35*max(dot(normalize(normal),normalize(vec3(-0.4,0.8,0.3))),0.0);
    outputColor=vec4(rgb/coverage*lighting,coverage);
}
