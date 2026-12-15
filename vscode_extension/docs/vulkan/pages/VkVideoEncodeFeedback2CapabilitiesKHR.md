[**VkVideoEncodeFeedback2CapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedback2CapabilitiesKHR.html) — Structure describing additional video encode feedback capabilities for a video profile

The `VkVideoEncodeFeedback2CapabilitiesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_feedback2
typedef struct VkVideoEncodeFeedback2CapabilitiesKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t maxPerPartitionFeedbackEntries;
    VkVideoEncodePerPartitionFeedbackFlagsKHR supportedPerPartitionEncodeFeedbackFlags;
} VkVideoEncodeFeedback2CapabilitiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxPerPartitionFeedbackEntries` specifies the maximum number of picture partitions for which the implementation supports capturing per picture partition video encode feedback values.
- `supportedPerPartitionEncodeFeedbackFlags` is a bitmask of [VkVideoEncodePerPartitionFeedbackFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagBitsKHR.html) values specifying the set of per picture partition video encode feedback values supported by [video encode feedback queries](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-video-encode-feedback).

## See Also

[VK\_KHR\_video\_encode\_feedback2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_feedback2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodePerPartitionFeedbackFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagsKHR.html)
