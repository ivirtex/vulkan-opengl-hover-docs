[**vkUpdateIndirectExecutionSetShaderEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetShaderEXT.html) — Update the contents of an indirect execution set

Shader object elements in an Indirect Execution Set can be updated by calling:

```c
// Provided by VK_EXT_device_generated_commands
void vkUpdateIndirectExecutionSetShaderEXT(
    VkDevice device,
    VkIndirectExecutionSetEXT indirectExecutionSet,
    uint32_t executionSetWriteCount,
    const VkWriteIndirectExecutionSetShaderEXT* pExecutionSetWrites);
```

## Parameters

- `device` is the logical device that owns the indirect execution set.
- `indirectExecutionSet` is the indirect execution set being updated.
- `executionSetWriteCount` is the number of elements in the `pExecutionSetWrites` array.
- `pExecutionSetWrites` is a pointer to an array of [VkWriteIndirectExecutionSetShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteIndirectExecutionSetShaderEXT.html) structures describing the elements to update.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetShaderEXT.html#_description)

### Host Synchronization

- Host access to `indirectExecutionSet` **must** be externally synchronized

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html), [VkWriteIndirectExecutionSetShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteIndirectExecutionSetShaderEXT.html)
