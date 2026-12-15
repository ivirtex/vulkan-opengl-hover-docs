[**vkBindVideoSessionMemoryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindVideoSessionMemoryKHR.html) — Bind Video Memory

To attach memory to a video session object, call:

```c
// Provided by VK_KHR_video_queue
VkResult vkBindVideoSessionMemoryKHR(
    VkDevice device,
    VkVideoSessionKHR videoSession,
    uint32_t bindSessionMemoryInfoCount,
    const VkBindVideoSessionMemoryInfoKHR* pBindSessionMemoryInfos);
```

## Parameters

- `device` is the logical device that owns the video session.
- `videoSession` is the video session to be bound with device memory.
- `bindSessionMemoryInfoCount` is the number of elements in `pBindSessionMemoryInfos`.
- `pBindSessionMemoryInfos` is a pointer to an array of `bindSessionMemoryInfoCount` [VkBindVideoSessionMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindVideoSessionMemoryInfoKHR.html) structures specifying memory regions to be bound to specific memory bindings of the video session.

## Description

The valid usage statements below refer to the [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure corresponding to a specific element of `pBindSessionMemoryInfos`, which is defined as follows:

- If the `memoryBindIndex` member of the element of `pBindSessionMemoryInfos` in question matches the `memoryBindIndex` member of one of the elements returned in `pMemoryRequirements` when [vkGetVideoSessionMemoryRequirementsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetVideoSessionMemoryRequirementsKHR.html) is called with the same `videoSession` and with `pMemoryRequirementsCount` equal to `bindSessionMemoryInfoCount`, then the `memoryRequirements` member of that element of `pMemoryRequirements` is the [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure corresponding to the element of `pBindSessionMemoryInfos` in question.
- Otherwise the element of `pBindSessionMemoryInfos` in question is said to not have a corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure.

### Valid Usage

- The memory binding of `videoSession` identified by the `memoryBindIndex` member of any element of `pBindSessionMemoryInfos` **must** not already be backed by a memory object
- The `memoryBindIndex` member of each element of `pBindSessionMemoryInfos` **must** be unique within `pBindSessionMemoryInfos`
- Each element of `pBindSessionMemoryInfos` **must** have a corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure
- If an element of `pBindSessionMemoryInfos` has a corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure, then the `memory` member of that element of `pBindSessionMemoryInfos` **must** have been allocated using one of the memory types allowed in the `memoryTypeBits` member of the corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure
- If an element of `pBindSessionMemoryInfos` has a corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure, then the `memoryOffset` member of that element of `pBindSessionMemoryInfos` **must** be an integer multiple of the `alignment` member of the corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure
- If an element of `pBindSessionMemoryInfos` has a corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure, then the `memorySize` member of that element of `pBindSessionMemoryInfos` **must** equal the `size` member of the corresponding [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html) structure

### Host Synchronization

- Host access to `videoSession` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkBindVideoSessionMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindVideoSessionMemoryInfoKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html)
