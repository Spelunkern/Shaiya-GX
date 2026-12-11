#version 450 core
layout(binding=0) uniform sampler2D sceneTexture;
layout(push_constant) uniform ToneParams { float power; int flip; int copyOnly; } params;
#define exponent params.power
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
void main(){
 vec2 uv=vUV;
 if(params.flip!=0)uv.y=1.0-uv.y;
 vec3 c=texture(sceneTexture,uv).rgb;
 if(params.copyOnly!=0){frag=vec4(c,1.0);return;}
 c=clamp(floor(pow(c*(255.0/256.0),vec3(exponent))*255.0+10.0),0.0,255.0)/255.0;
 frag=vec4(c,1.0); }
