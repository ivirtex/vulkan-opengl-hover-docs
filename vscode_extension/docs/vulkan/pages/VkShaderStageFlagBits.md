[**VkShaderStageFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) — Bitmask specifying a pipeline stage

Bits which **can** be set by commands and structures, specifying one or more shader stages, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkShaderStageFlagBits {
    VK_SHADER_STAGE_VERTEX_BIT = 0x00000001,
    VK_SHADER_STAGE_TESSELLATION_CONTROL_BIT = 0x00000002,
    VK_SHADER_STAGE_TESSELLATION_EVALUATION_BIT = 0x00000004,
    VK_SHADER_STAGE_GEOMETRY_BIT = 0x00000008,
    VK_SHADER_STAGE_FRAGMENT_BIT = 0x00000010,
    VK_SHADER_STAGE_COMPUTE_BIT = 0x00000020,
    VK_SHADER_STAGE_ALL_GRAPHICS = 0x0000001F,
    VK_SHADER_STAGE_ALL = 0x7FFFFFFF,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_RAYGEN_BIT_KHR = 0x00000100,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_ANY_HIT_BIT_KHR = 0x00000200,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_CLOSEST_HIT_BIT_KHR = 0x00000400,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_MISS_BIT_KHR = 0x00000800,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_INTERSECTION_BIT_KHR = 0x00001000,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_SHADER_STAGE_CALLABLE_BIT_KHR = 0x00002000,
  // Provided by VK_EXT_mesh_shader
    VK_SHADER_STAGE_TASK_BIT_EXT = 0x00000040,
  // Provided by VK_EXT_mesh_shader
    VK_SHADER_STAGE_MESH_BIT_EXT = 0x00000080,
  // Provided by VK_HUAWEI_subpass_shading
    VK_SHADER_STAGE_SUBPASS_SHADING_BIT_HUAWEI = 0x00004000,
  // Provided by VK_HUAWEI_cluster_culling_shader
    VK_SHADER_STAGE_CLUSTER_CULLING_BIT_HUAWEI = 0x00080000,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_RAYGEN_BIT_NV = VK_SHADER_STAGE_RAYGEN_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_ANY_HIT_BIT_NV = VK_SHADER_STAGE_ANY_HIT_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_CLOSEST_HIT_BIT_NV = VK_SHADER_STAGE_CLOSEST_HIT_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_MISS_BIT_NV = VK_SHADER_STAGE_MISS_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_INTERSECTION_BIT_NV = VK_SHADER_STAGE_INTERSECTION_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_SHADER_STAGE_CALLABLE_BIT_NV = VK_SHADER_STAGE_CALLABLE_BIT_KHR,
  // Provided by VK_NV_mesh_shader
    VK_SHADER_STAGE_TASK_BIT_NV = VK_SHADER_STAGE_TASK_BIT_EXT,
  // Provided by VK_NV_mesh_shader
    VK_SHADER_STAGE_MESH_BIT_NV = VK_SHADER_STAGE_MESH_BIT_EXT,
} VkShaderStageFlagBits;
```

## Description

- [VK\_SHADER\_STAGE\_VERTEX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the vertex stage.
- [VK\_SHADER\_STAGE\_TESSELLATION\_CONTROL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the tessellation control stage.
- [VK\_SHADER\_STAGE\_TESSELLATION\_EVALUATION\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the tessellation evaluation stage.
- [VK\_SHADER\_STAGE\_GEOMETRY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the geometry stage.
- [VK\_SHADER\_STAGE\_FRAGMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the fragment stage.
- [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the compute stage.
- [VK\_SHADER\_STAGE\_ALL\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) is a combination of bits used as shorthand to specify all graphics stages defined above (excluding the compute stage).
- [VK\_SHADER\_STAGE\_ALL](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) is a combination of bits used as shorthand to specify all shader stages supported by the device, including all additional stages which are introduced by extensions.
- [VK\_SHADER\_STAGE\_TASK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the task stage.
- [VK\_SHADER\_STAGE\_MESH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the mesh stage.
- [VK\_SHADER\_STAGE\_CLUSTER\_CULLING\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the cluster culling stage.
- [VK\_SHADER\_STAGE\_RAYGEN\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the ray generation stage.
- [VK\_SHADER\_STAGE\_ANY\_HIT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the any-hit stage.
- [VK\_SHADER\_STAGE\_CLOSEST\_HIT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the closest hit stage.
- [VK\_SHADER\_STAGE\_MISS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the miss stage.
- [VK\_SHADER\_STAGE\_INTERSECTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the intersection stage.
- [VK\_SHADER\_STAGE\_CALLABLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifies the callable stage.

> [VK\_SHADER\_STAGE\_ALL\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) only includes the original five graphics stages included in Vulkan 1.0, and not any stages added by extensions. Thus, it may not have the desired effect in all cases.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [vkCmdBindShadersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindShadersEXT.html), [vkGetShaderInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderInfoAMD.html)
