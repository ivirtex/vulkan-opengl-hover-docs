[**VkVideoProfileListInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileListInfoKHR.html) — Structure specifying one or more video profiles used in conjunction

The `VkVideoProfileListInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_queue
typedef struct VkVideoProfileListInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint32_t profileCount;
    const VkVideoProfileInfoKHR* pProfiles;
} VkVideoProfileListInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `profileCount` is the number of elements in the `pProfiles` array.
- `pProfiles` is a pointer to an array of [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structures.

## Description

> Video transcoding is an example of a use case that necessitates the Specification of multiple profiles in various contexts.

When the application provides a video decode profile and one or more video encode profiles in the profile list, the implementation ensures that any capabilities returned or resources created are suitable for the video transcoding use cases without the need for manual data transformations.

### Valid Usage

- `pProfiles` **must** not contain more than one element whose `videoCodecOperation` member specifies a decode operation

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)
