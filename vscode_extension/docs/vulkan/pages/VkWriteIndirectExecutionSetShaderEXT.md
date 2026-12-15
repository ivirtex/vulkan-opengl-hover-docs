[**VkWriteIndirectExecutionSetShaderEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteIndirectExecutionSetShaderEXT.html) — Struct specifying shader object update information for an indirect execution set

The `VkWriteIndirectExecutionSetShaderEXT` structure is defined as:

```c
// Provided by VK_EXT_device_generated_commands with VK_EXT_shader_object
typedef struct VkWriteIndirectExecutionSetShaderEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t index;
    VkShaderEXT shader;
} VkWriteIndirectExecutionSetShaderEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `index` is the element of the set to update.
- `shader` is the shader to store in the indirect execution set.

## Description

Shaders need not be stored in the Indirect Execution Set according to their stage. The only restriction for shader indices within a set is that the value of the index **must** be less than the maximum number of shaders in the set.

### Valid Usage

- `index` **must** be less than `VkIndirectExecutionSetShaderInfoEXT`::`maxShaderCount`
- `shader` **must** have been created with [VK\_SHADER\_CREATE\_INDIRECT\_BINDABLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html)
- A shader created with the same [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) **must** have been passed in the `VkIndirectExecutionSetShaderInfoEXT`::`pInitialShaders` array
- `index` **must** not be in use by submitted command buffers

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkUpdateIndirectExecutionSetShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetShaderEXT.html)
