[**vkCmdControlVideoCodingKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) — Control video coding parameters

To apply dynamic controls to the bound video session object, call:

```c
// Provided by VK_KHR_video_queue
void vkCmdControlVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoCodingControlInfoKHR* pCodingControlInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pCodingControlInfo` is a pointer to a [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html) structure specifying the control parameters.

## Description

The control parameters provided in this call are applied to the video session at the time the command executes on the device and are in effect until a subsequent call to this command with the same video session bound changes the corresponding control parameters.

A newly created video session **must** be reset before performing video coding operations using it by including [VK\_VIDEO\_CODING\_CONTROL\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) in `pCodingControlInfo->flags`. The reset operation also returns all DPB slots of the video session to the [inactive state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states). Correspondingly, any DPB slot index associated with the [bound reference picture resources](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#bound-reference-picture-resources) is removed.

For encode sessions, the reset operation returns [rate control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control) configuration to implementation default settings and sets the [video encode quality level](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quality-level) to zero.

After video coding operations are performed using a video session, the reset operation **can** be used to return the video session to the same *initial* state as after the reset of a newly created video session. This **can** be used, for example, when different video sequences are needed to be processed with the same video session object.

If `pCodingControlInfo->flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), then the command replaces the [rate control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control) configuration maintained by the video session with the configuration specified in the [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure included in the `pCodingControlInfo->pNext` chain.

If `pCodingControlInfo->flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_QUALITY\_LEVEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), then the command changes the current [video encode quality level](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quality-level) to the value specified in the `qualityLevel` member of the [VkVideoEncodeQualityLevelInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelInfoKHR.html) structure included in the `pCodingControlInfo->pNext` chain.

### Valid Usage

- If `pCodingControlInfo->flags` does not include [VK\_VIDEO\_CODING\_CONTROL\_RESET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), then the bound video session **must** not be in [uninitialized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-session-uninitialized) state at the time the command is executed on the device
- If the bound video session was not created with an encode operation, then `pCodingControlInfo->flags` **must** not include [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html) or [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_QUALITY\_LEVEL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Inside
- **Supported Queue Types** VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action

### Conditional Rendering

vkCmdControlVideoCodingKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)
