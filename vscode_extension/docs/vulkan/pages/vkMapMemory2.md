[**vkMapMemory2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html) — Map a memory object into application address space

To retrieve a host virtual address pointer to a region of a mappable memory object, call:

```c
// Provided by VK_VERSION_1_4
VkResult vkMapMemory2(
    VkDevice device,
    const VkMemoryMapInfo* pMemoryMapInfo,
    void** ppData);
```

```c
// Provided by VK_KHR_map_memory2
// Equivalent to vkMapMemory2
VkResult vkMapMemory2KHR(
    VkDevice device,
    const VkMemoryMapInfo* pMemoryMapInfo,
    void** ppData);
```

## Parameters

- `device` is the logical device that owns the memory.
- `pMemoryMapInfo` is a pointer to a [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html) structure describing parameters of the map.
- `ppData` is a pointer to a `void *` variable in which is returned a host-accessible pointer to the beginning of the mapped range. This pointer minus [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html)::`offset` **must** be aligned to at least [VkPhysicalDeviceLimits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLimits.html)::`minMemoryMapAlignment`.

## Description

This function behaves identically to [vkMapMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory.html) except that it gets its parameters via an extensible structure pointer rather than directly as function arguments.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_MEMORY_MAP_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html)
