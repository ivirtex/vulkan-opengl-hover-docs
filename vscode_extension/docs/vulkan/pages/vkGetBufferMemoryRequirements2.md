[**vkGetBufferMemoryRequirements2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements2.html) — Returns the memory requirements for specified Vulkan object

To determine the memory requirements for a buffer resource, call:

```c
// Provided by VK_VERSION_1_1
void vkGetBufferMemoryRequirements2(
    VkDevice device,
    const VkBufferMemoryRequirementsInfo2* pInfo,
    VkMemoryRequirements2* pMemoryRequirements);
```

```c
// Provided by VK_KHR_get_memory_requirements2
// Equivalent to vkGetBufferMemoryRequirements2
void vkGetBufferMemoryRequirements2KHR(
    VkDevice device,
    const VkBufferMemoryRequirementsInfo2* pInfo,
    VkMemoryRequirements2* pMemoryRequirements);
```

## Parameters

- `device` is the logical device that owns the buffer.
- `pInfo` is a pointer to a [VkBufferMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryRequirementsInfo2.html) structure containing parameters required for the memory requirements query.
- `pMemoryRequirements` is a pointer to a [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html) structure in which the memory requirements of the buffer object are returned.

## See Also

[VK\_KHR\_get\_memory\_requirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkBufferMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryRequirementsInfo2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html)
