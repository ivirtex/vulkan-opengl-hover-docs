[**VkRayTracingShaderGroupCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupCreateInfoNV.html) — Structure specifying shaders in a shader group

The `VkRayTracingShaderGroupCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkRayTracingShaderGroupCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkRayTracingShaderGroupTypeKHR type;
    uint32_t generalShader;
    uint32_t closestHitShader;
    uint32_t anyHitShader;
    uint32_t intersectionShader;
} VkRayTracingShaderGroupCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is the type of hit group specified in this structure.
- `generalShader` is the index of the ray generation, miss, or callable shader from [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` in the group if the shader group has `type` of [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_GENERAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html), and [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) otherwise.
- `closestHitShader` is the optional index of the closest hit shader from [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` in the group if the shader group has `type` of [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_TRIANGLES\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) or [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html), and [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) otherwise.
- `anyHitShader` is the optional index of the any-hit shader from [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` in the group if the shader group has `type` of [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_TRIANGLES\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) or [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html), and [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) otherwise.
- `intersectionShader` is the index of the intersection shader from [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` in the group if the shader group has `type` of [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html), and [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) otherwise.

### Valid Usage

- If `type` is [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_GENERAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) then `generalShader` **must** be a valid index into [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` referring to a shader of [VK\_SHADER\_STAGE\_RAYGEN\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), [VK\_SHADER\_STAGE\_MISS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), or [VK\_SHADER\_STAGE\_CALLABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- If `type` is [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_GENERAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) then `closestHitShader`, `anyHitShader`, and `intersectionShader` **must** be [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html)
- If `type` is [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_PROCEDURAL\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) then `intersectionShader` **must** be a valid index into [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` referring to a shader of [VK\_SHADER\_STAGE\_INTERSECTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- If `type` is [VK\_RAY\_TRACING\_SHADER\_GROUP\_TYPE\_TRIANGLES\_HIT\_GROUP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeNV.html) then `intersectionShader` **must** be [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html)
- `closestHitShader` **must** be either [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) or a valid index into [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` referring to a shader of [VK\_SHADER\_STAGE\_CLOSEST\_HIT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)
- `anyHitShader` **must** be either [VK\_SHADER\_UNUSED\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_NV.html) or a valid index into [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html)::`pStages` referring to a shader of [VK\_SHADER\_STAGE\_ANY\_HIT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html)

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html), [VkRayTracingShaderGroupTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingShaderGroupTypeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
