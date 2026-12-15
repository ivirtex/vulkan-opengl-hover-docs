[**vkUnmapMemory2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html) — Unmap a previously mapped memory object

To unmap a memory object once host access to it is no longer needed by the application, call:

```c
// Provided by VK_VERSION_1_4
VkResult vkUnmapMemory2(
    VkDevice device,
    const VkMemoryUnmapInfo* pMemoryUnmapInfo);
```

```c
// Provided by VK_KHR_map_memory2
// Equivalent to vkUnmapMemory2
VkResult vkUnmapMemory2KHR(
    VkDevice device,
    const VkMemoryUnmapInfo* pMemoryUnmapInfo);
```

## Parameters

- `device` is the logical device that owns the memory.
- `pMemoryUnmapInfo` is a pointer to a [VkMemoryUnmapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfo.html) structure describing parameters of the unmap.

## Description

This function behaves identically to [vkUnmapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory.html) except that it gets its parameters via an extensible structure pointer rather than directly as function arguments.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryUnmapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfo.html)
