[**VkDispatchIndirect2InfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirect2InfoKHR.html) — Dispatch indirect info

`VkDispatchIndirect2InfoKHR` is defined as:

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkDispatchIndirect2InfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkDeviceAddressRangeKHR addressRange;
    VkAddressCommandFlagsKHR addressFlags;
} VkDispatchIndirect2InfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `addressRange` is the [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) containing dispatch parameters.
- `addressFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the flags for the address range.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirect2InfoKHR.html#_description)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdDispatchIndirect2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect2KHR.html)
