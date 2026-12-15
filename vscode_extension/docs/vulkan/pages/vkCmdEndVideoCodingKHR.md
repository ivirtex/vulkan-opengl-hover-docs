[**vkCmdEndVideoCodingKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndVideoCodingKHR.html) — End video coding scope

To end a video coding scope, call:

```c
// Provided by VK_KHR_video_queue
void vkCmdEndVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoEndCodingInfoKHR* pEndCodingInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pEndCodingInfo` is a pointer to a [VkVideoEndCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEndCodingInfoKHR.html) structure specifying the parameters for ending the video coding scope.

## Description

After ending a video coding scope, the video session object, the optional video session parameters object, and all [reference picture resources](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#bound-reference-picture-resources) previously bound by the corresponding [vkCmdBeginVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginVideoCodingKHR.html) command are *unbound*.

### Valid Usage

- There **must** be no [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active) queries

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Inside
- **Supported Queue Types** VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action, State

### Conditional Rendering

vkCmdEndVideoCodingKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkVideoEndCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEndCodingInfoKHR.html)
