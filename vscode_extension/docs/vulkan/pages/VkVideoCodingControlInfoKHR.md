[**VkVideoCodingControlInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html) — Structure specifying video coding control parameters

The `VkVideoCodingControlInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoCodingControlInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkVideoCodingControlFlagsKHR flags;
} VkVideoCodingControlInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkVideoCodingControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagsKHR.html) specifying control flags.

### Valid Usage

- If `flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), then the `pNext` chain **must** include a [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure
- If `flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_QUALITY\_LEVEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), then the `pNext` chain **must** include a [VkVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelInfoKHR.html) structure

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoCodingControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagsKHR.html), [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html)
