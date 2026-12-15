[**VkCopyDeviceMemoryInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyDeviceMemoryInfoKHR.html) — Structure specifying a buffer copy operation

The `VkCopyDeviceMemoryInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkCopyDeviceMemoryInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t regionCount;
    const VkDeviceMemoryCopyKHR* pRegions;
} VkCopyDeviceMemoryInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `regionCount` is the number of copies to be performed.
- `pRegions` is a pointer to an array of [VkDeviceMemoryCopyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryCopyKHR.html) structures describing individual copy operations between two memory ranges.

### Valid Usage

- Each memory location accessed by this command **must** not be accessed as both a source region and a destination region, as specified by `pRegions`
- Each memory location accessed by this command **must** not be accessed as more than one destination region, as specified by `pRegions`

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkDeviceMemoryCopyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryCopyKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryKHR.html)
