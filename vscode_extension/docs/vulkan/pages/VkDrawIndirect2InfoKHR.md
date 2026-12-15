[**VkDrawIndirect2InfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html) — Draw indirect info

`VkDrawIndirect2InfoKHR` is defined as:

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkDrawIndirect2InfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkStridedDeviceAddressRangeKHR addressRange;
    VkAddressCommandFlagsKHR addressFlags;
    uint32_t drawCount;
} VkDrawIndirect2InfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `addressRange` is the [VkStridedDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRangeKHR.html) containing draw parameters.
- `addressFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the flags for the address range.
- `drawCount` is the number of draws to execute, and **can** be zero.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html#_description)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkStridedDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRangeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdDrawIndexedIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect2KHR.html), [vkCmdDrawIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect2KHR.html), [vkCmdDrawMeshTasksIndirect2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirect2EXT.html)
