[**VkIndirectExecutionSetShaderInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderInfoEXT.html) — Struct specifying parameters of a newly created indirect execution set containing only shader objects

The `VkIndirectExecutionSetShaderInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectExecutionSetShaderInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t shaderCount;
    const VkShaderEXT* pInitialShaders;
    const VkIndirectExecutionSetShaderLayoutInfoEXT* pSetLayoutInfos;
    uint32_t maxShaderCount;
    uint32_t pushConstantRangeCount;
    const VkPushConstantRange* pPushConstantRanges;
} VkIndirectExecutionSetShaderInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `shaderCount` is the number of members in the `pInitialShaders` and `pSetLayoutInfos` arrays.
- `pInitialShaders` is a pointer to an array containing a [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html) object for each shader stage that will be used in the set. These shaders will be automatically added to the set beginning at index `0`.
- `pSetLayoutInfos` is `NULL` or a pointer to an array containing a [VkIndirectExecutionSetShaderLayoutInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderLayoutInfoEXT.html) used by each corresponding `pInitialShaders` shader stage in the set.
- `maxShaderCount` is the maximum number of shader objects stored in the set.
- `pushConstantRangeCount` is the number of members in the `pPushConstantRanges` array.
- `pPushConstantRanges` is a pointer to the array of [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html) ranges used by all shaders in the set.

## Description

The characteristics of `pInitialShaders` will be used to validate all shaders added to the set even if they are removed from the set or destroyed.

When an Indirect Execution Set created with shader objects is used, `pInitialShaders` constitutes the initial shader state.

If `pSetLayoutInfos` is `NULL`, the descriptor layout parameters are inherited from the shader object.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderInfoEXT.html#_description)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectExecutionSetInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetInfoEXT.html), [VkIndirectExecutionSetShaderLayoutInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderLayoutInfoEXT.html), [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html), [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
