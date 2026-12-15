[**VkPhysicalDeviceNestedCommandBufferPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceNestedCommandBufferPropertiesEXT.html) — Structure describing the nested command buffer limits of an implementation

The `VkPhysicalDeviceNestedCommandBufferPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_nested_command_buffer
typedef struct VkPhysicalDeviceNestedCommandBufferPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t maxCommandBufferNestingLevel;
} VkPhysicalDeviceNestedCommandBufferPropertiesEXT;
```

## Members

The members of the `VkPhysicalDeviceNestedCommandBufferPropertiesEXT` structure describe the following features:

## Description

- `maxCommandBufferNestingLevel` indicates the maximum nesting level of calls to [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) from [Secondary Command Buffers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary). A `maxCommandBufferNestingLevel` of `UINT32_MAX` means there is no limit to the nesting level.

If the `VkPhysicalDeviceNestedCommandBufferPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_nested\_command\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_nested_command_buffer.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
