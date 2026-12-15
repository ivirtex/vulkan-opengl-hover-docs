[**VkGeneratedCommandsMemoryRequirementsInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsMemoryRequirementsInfoEXT.html) — Structure specifying parameters for the reservation of preprocess buffer space

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkGeneratedCommandsMemoryRequirementsInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkIndirectExecutionSetEXT indirectExecutionSet;
    VkIndirectCommandsLayoutEXT indirectCommandsLayout;
    uint32_t maxSequenceCount;
    uint32_t maxDrawCount;
} VkGeneratedCommandsMemoryRequirementsInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `indirectExecutionSet` is the indirect execution set to be used for binding shaders.
- `indirectCommandsLayout` is the [VkIndirectCommandsLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutEXT.html) that this buffer memory is intended to be used with.
- `maxSequenceCount` is the maximum number of sequences that this buffer memory can be used with.
- `maxDrawCount` is the maximum number of indirect draws that can be executed by any COUNT-type multi-draw indirect tokens. The draw count in the indirect buffer is clamped to this value for these token types.

## Description

If the action command token for the layout is not a COUNT-type multi-draw indirect token, `maxDrawCount` is ignored.

### Valid Usage

- `maxSequencesCount` **must** be less than or equal to [VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsPropertiesEXT.html)::`maxIndirectSequenceCount`
- If `indirectCommandsLayout` was created with a token sequence that contained the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token, `indirectExecutionSet` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- If `indirectCommandsLayout` was created with a token sequence that contained the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token, the shader stages used to create the initial shader state of `indirectExecutionSet` **must** equal the [VkIndirectCommandsExecutionSetTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsExecutionSetTokenEXT.html)::`shaderStages` used to create `indirectCommandsLayout`
- If `indirectCommandsLayout` was not created with a token sequence that contained the [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html) token, `indirectExecutionSet` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html)
- When not ignored, `maxDrawCount` × `maxSequenceCount` **must** be less than 2^24
- If `indirectExecutionSet` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), either a [VkGeneratedCommandsPipelineInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsPipelineInfoEXT.html) or a [VkGeneratedCommandsShaderInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeneratedCommandsShaderInfoEXT.html) **must** be included in the `pNext` chain

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkIndirectCommandsLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutEXT.html), [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetGeneratedCommandsMemoryRequirementsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGeneratedCommandsMemoryRequirementsEXT.html)
