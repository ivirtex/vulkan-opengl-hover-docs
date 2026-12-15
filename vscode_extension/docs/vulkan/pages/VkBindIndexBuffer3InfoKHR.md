[**VkBindIndexBuffer3InfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBuffer3InfoKHR.html) — Index buffer binding info

`VkBindIndexBuffer3InfoKHR` is defined as:

```c
// Provided by VK_KHR_device_address_commands
typedef struct VkBindIndexBuffer3InfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkDeviceAddressRangeKHR addressRange;
    VkAddressCommandFlagsKHR addressFlags;
    VkIndexType indexType;
} VkBindIndexBuffer3InfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `addressRange` is the [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) of the address range to bind.
- `addressFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the flags for the address range.
- `indexType` is a [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html) value specifying the size of the indices.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBuffer3InfoKHR.html#_description)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBindIndexBuffer3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer3KHR.html)
