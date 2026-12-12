// Realistic Water: depth-coloured, rippled water lit from GX's sun.

// toEye points from the surface to the eye, in world space.
vec4 realisticWater(vec2 spot, vec3 toEye, float depth, float clock, vec2 screen, float sunLit) {
 const float speed = 0.055;
 vec2 uvA = spot*0.05 + vec2(1.0,0.35)*clock*speed;
 vec2 uvB = spot*0.05*1.43 + vec2(-0.6,0.8)*clock*speed*0.7;
 vec2 ripple = mix(texture(waterNormalA, uvA).xy, texture(waterNormalB, uvB).xy, 0.5) - 0.5;
 vec3 v = normalize(toEye);
 // Ripples smaller than a pixel only sparkle: calm the surface far away.
 float near = 1.0/(1.0 + length(toEye)/60.0);
 // The first metre of depth has no reflection or highlights of its own, so
 // the coast never turns white.
 float shore = smoothstep(0.0, 1.0, depth);
 float relief = mix(0.3, 0.9, near);
 vec3 n = normalize(vec3(ripple.x*relief, 1.0, ripple.y*relief));
 float fade = clamp(depth/6.0, 0.0, 1.0);
 // Fresnel on the flat plane, in a narrow range so every angle reads alike.
 float fresnel = pow(1.0-clamp(v.y,0.0,1.0), 4.0);

 vec3 albedo = mix(vec3(0.18,0.46,0.54), vec3(0.025,0.13,0.27), fade);
 float detail = clamp(dot(ripple, vec2(0.8,-0.6))*5.0, -0.4, 0.4);
 albedo = max(albedo + vec3(0.40,0.58,0.78)*detail*0.13*near*shore, vec3(0.0));
 albedo *= mix(0.6,1.0,sunLit);

 // Without a reflection target the surface mirrors the haze.
 vec3 mirrored = hasWaterReflection != 0 ? texture(waterReflection, screen + n.xz*0.045*near*shore).rgb : fogColor;
 vec3 color = mix(albedo, mirrored, (0.08 + fresnel*0.5)*shore);

 // The sun 40 degrees high, on the side of the sky where GX draws it.
 const vec3 sun = vec3(0.0, 0.643, 0.766);
 float facing = max(dot(n, normalize(v+sun)), 0.0);
 float glint = (pow(facing, 600.0)*0.9*near + pow(facing, 60.0)*0.1) * near * shore;
 glint *= smoothstep(0.55,1.0,sunLit);

 float alpha = clamp(mix(mix(0.22,0.9,fade), 1.0, fresnel*0.5), 0.0, 1.0);
 // Shorelines thin out instead of ending in a hard edge.
 alpha *= smoothstep(0.0, 0.4, depth);
 color += vec3(1.0,0.93,0.78)*glint;
 return vec4(clamp(color,0.0,1.0), clamp(alpha + glint, 0.0, 1.0));
}
