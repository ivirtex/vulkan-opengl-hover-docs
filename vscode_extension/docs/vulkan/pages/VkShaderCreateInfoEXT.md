[**VkShaderCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) — Structure specifying parameters of a newly created shader

The `VkShaderCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_shader_object
typedef struct VkShaderCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkShaderCreateFlagsEXT flags;
    VkShaderStageFlagBits stage;
    VkShaderStageFlags nextStage;
    VkShaderCodeTypeEXT codeType;
    size_t codeSize;
    const void* pCode;
    const char* pName;
    uint32_t setLayoutCount;
    const VkDescriptorSetLayout* pSetLayouts;
    uint32_t pushConstantRangeCount;
    const VkPushConstantRange* pPushConstantRanges;
    const VkSpecializationInfo* pSpecializationInfo;
} VkShaderCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkShaderCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html) describing additional parameters of the shader.
- `stage` is a [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) value specifying a single shader stage.
- `nextStage` is a bitmask of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying which stages **can** be used as a logically next bound stage when drawing with the shader bound. A value of zero indicates this shader stage **must** be the last one.
- `codeType` is a [VkShaderCodeTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) value specifying the type of the shader code pointed to by `pCode`.
- `codeSize` is the size in bytes of the shader code pointed to by `pCode`.
- `pCode` is a pointer to the shader code to use to create the shader.
- `pName` is a pointer to a null-terminated UTF-8 string specifying the entry point name of the shader for this stage.
- `setLayoutCount` is the number of descriptor set layouts pointed to by `pSetLayouts`.
- `pSetLayouts` is a pointer to an array of [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html) objects used by the shader stage. The implementation **must** not access these objects outside of the duration of the command this structure is passed to.
- `pushConstantRangeCount` is the number of push constant ranges pointed to by `pPushConstantRanges`.
- `pPushConstantRanges` is a pointer to an array of [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html) structures used by the shader stage.
- `pSpecializationInfo` is a pointer to a [VkSpecializationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationInfo.html) structure, as described in [Specialization Constants](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-specialization-constants), or `NULL`.

## Description

When determining [pipeline layout compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-compatibility), compatibility is determined as if the shader was created with a pipeline layout object that was created with identical values of `setLayoutCount`, `pSetLayouts`, `pushConstantRangeCount`, and `pPushConstantRanges`, and with [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html)::`flags` set to 0. If `flags` includes [VK\_SHADER\_CREATE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html), the shader is not considered created with a pipeline layout.

When specifying descriptor heap mappings, only mappings corresponding to bindings that are actually present in the SPIR-V shader affect compilation. Mappings are ignored when `codeType` is [VK\_SHADER\_CODE\_TYPE\_BINARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html). The resulting compiled binary from two different SPIR-V shaders which would have identical bit patterns **must** remain identical even if the mapping entries vary in any of the following ways:

- Different numbers of unused mapping structures
- Different binding counts for unused bindings
- Unused parameters in mapping structures (e.g. sampler offsets)
- Ignored parameters in mapping structures
- Different order of mapping structures, used or unused

> Calculating the same offset in a mapping via different parameter values is not guaranteed to provide identical results.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html#_description)

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html), [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html), [VkShaderCodeTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html), [VkShaderCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagsEXT.html), [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkSpecializationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpecializationInfo.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateShadersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShadersEXT.html)
