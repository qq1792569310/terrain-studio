#version 450
layout(set=0,binding=1) uniform sampler2D textures[4];
layout(push_constant) uniform Draw { mat4 world; vec4 tint; vec4 params; } draw;
layout(location=0) in vec2 uv;
layout(location=1) in vec4 color;
layout(location=2) in vec3 normal;
layout(location=0) out vec4 outputColor;
void main() {
    vec4 pixel=texture(textures[0],uv)*color;
    pixel.a*=draw.params.x;
    if(pixel.a<=draw.params.y || pixel.a<=0.0)discard;
    vec3 n=normal;
    if(draw.params.w>0.5 && !gl_FrontFacing)n=-n;
    float lighting=draw.params.z>0.5?1.0:0.65+0.35*max(dot(normalize(n),normalize(vec3(-0.4,0.8,0.3))),0.0);
    outputColor=vec4(pixel.rgb*lighting,pixel.a);
}
