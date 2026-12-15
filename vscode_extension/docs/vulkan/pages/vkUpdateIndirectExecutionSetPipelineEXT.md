[**vkUpdateIndirectExecutionSetPipelineEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetPipelineEXT.html) — Update the contents of an indirect execution set

Pipeline elements in an Indirect Execution Set can be updated by calling:

```c
// Provided by VK_EXT_device_generated_commands
void vkUpdateIndirectExecutionSetPipelineEXT(
    VkDevice device,
    VkIndirectExecutionSetEXT indirectExecutionSet,
    uint32_t executionSetWriteCount,
    const VkWriteIndirectExecutionSetPipelineEXT* pExecutionSetWrites);
```

## Parameters

- `device` is the logical device that owns the indirect execution set.
- `indirectExecutionSet` is the indirect execution set being updated.
- `executionSetWriteCount` is the number of elements in the `pExecutionSetWrites` array.
- `pExecutionSetWrites` is a pointer to an array of [VkWriteIndirectExecutionSetPipelineEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteIndirectExecutionSetPipelineEXT.html) structures describing the elements to update.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateIndirectExecutionSetPipelineEXT.html#_description)

### Host Synchronization

- Host access to `indirectExecutionSet` **must** be externally synchronized

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html), [VkWriteIndirectExecutionSetPipelineEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteIndirectExecutionSetPipelineEXT.html)
