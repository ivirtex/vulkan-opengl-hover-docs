[**VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR.html) — Structure specifying enabled per picture partition video encode feedback values

The `VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_feedback2
typedef struct VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t maxPerPartitionFeedbackEntries;
    VkVideoEncodePerPartitionFeedbackFlagsKHR perPartitionEncodeFeedbackFlags;
} VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxPerPartitionFeedbackEntries` specifies the maximum number of picture partitions for which per picture partition video encode feedback values **can** be captured by queries of the new pool.
- `perPartitionEncodeFeedbackFlags` is a bitmask of [VkVideoEncodePerPartitionFeedbackFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagBitsKHR.html) values specifying the set of enabled per picture partition video encode feedback values captured by queries of the new pool.

## See Also

[VK\_KHR\_video\_encode\_feedback2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_feedback2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodePerPartitionFeedbackFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagsKHR.html)
