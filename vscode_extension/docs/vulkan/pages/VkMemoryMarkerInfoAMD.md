[**VkMemoryMarkerInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMarkerInfoAMD.html) — Memory marker write info

`VkMemoryMarkerInfoAMD` is defined as:

```c
// Provided by VK_KHR_device_address_commands with VK_AMD_buffer_marker
typedef struct VkMemoryMarkerInfoAMD {
    VkStructureType sType;
    const void* pNext;
    VkPipelineStageFlags2KHR stage;
    VkDeviceAddressRangeKHR dstRange;
    VkAddressCommandFlagsKHR dstFlags;
    uint32_t marker;
} VkMemoryMarkerInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stage` specifies the pipeline stage whose completion triggers the marker write.
- `dstRange` is the [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html) where the marker will be written.
- `dstFlags` is a [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html) value defining the copy flags for the destination address range.
- `marker` is the 32-bit value of the marker.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMarkerInfoAMD.html#_description)

## See Also

[VK\_AMD\_buffer\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_buffer_marker.html), [VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkAddressCommandFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCommandFlagsKHR.html), [VkDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeKHR.html), [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdWriteMarkerToMemoryAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMarkerToMemoryAMD.html)
