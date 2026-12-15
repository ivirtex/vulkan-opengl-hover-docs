[**VkIndirectExecutionSetShaderLayoutInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderLayoutInfoEXT.html) — Struct specifying descriptor layout parameters of a newly created indirect execution set containing only shader objects

The `VkIndirectExecutionSetShaderLayoutInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_device_generated_commands
typedef struct VkIndirectExecutionSetShaderLayoutInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t setLayoutCount;
    const VkDescriptorSetLayout* pSetLayouts;
} VkIndirectExecutionSetShaderLayoutInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `setLayoutCount` is the number of members in the `pSetLayouts` array.
- `pSetLayouts` is a pointer to an array containing [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html) objects used by the shader stage. The implementation **must** not access these objects outside of the duration of the command this structure is passed to.

### Valid Usage

- All members of `pSetLayouts` **must** not contain descriptors of type [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html), [VkIndirectExecutionSetShaderInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetShaderInfoEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
