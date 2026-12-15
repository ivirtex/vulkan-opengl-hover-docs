[**vkCreateIndirectExecutionSetEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIndirectExecutionSetEXT.html) — Create an indirect execution set

Indirect Execution Sets are created by calling:

```c
// Provided by VK_EXT_device_generated_commands
VkResult vkCreateIndirectExecutionSetEXT(
    VkDevice device,
    const VkIndirectExecutionSetCreateInfoEXT* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkIndirectExecutionSetEXT* pIndirectExecutionSet);
```

## Parameters

- `device` is the logical device that creates the indirect execution set.
- `pCreateInfo` is a pointer to a [VkIndirectExecutionSetCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetCreateInfoEXT.html) structure containing parameters affecting creation of the indirect execution set.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pIndirectExecutionSet` is a pointer to a [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html) handle in which the resulting indirect execution set is returned.

### Valid Usage

- The [`VkPhysicalDeviceDeviceGeneratedCommandsFeaturesEXT`::`deviceGeneratedCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedCommands) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkIndirectExecutionSetCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetCreateInfoEXT.html), [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html)
