[**vkCmdBeginVideoCodingKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginVideoCodingKHR.html) — Begin video coding scope

To begin a video coding scope, call:

```c
// Provided by VK_KHR_video_queue
void vkCmdBeginVideoCodingKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoBeginCodingInfoKHR* pBeginInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pBeginInfo` is a pointer to a [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html) structure specifying the parameters of the video coding scope, including the video session and video session parameters object to use.

## Description

After beginning a video coding scope, the video session object specified in `pBeginInfo->videoSession` is *bound* to the command buffer, and the command buffer is ready to record video coding operations. Similarly, if `pBeginInfo->videoSessionParameters` is not `VK_NULL_HANDLE`, it is also *bound* to the command buffer, and video coding operations **can** refer to the codec-specific parameters stored in it.

This command also establishes the set of *bound reference picture resources* that **can** be used as [reconstructed pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) or [reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) within the video coding scope. Each element of this set consists of a [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) and the [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) index associated with it, if there is one.

The set of bound reference picture resources is immutable within a video coding scope, however, the DPB slot index associated with any of the bound reference picture resources **can** change during the video coding scope in response to video coding operations.

The [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structures provided as the elements of `pBeginInfo->pReferenceSlots` are interpreted by this command as follows:

- If `slotIndex` is non-negative and `pPictureResource` is not `NULL`, then the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) defined by the [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html) structure pointed to by `pPictureResource` is added to the set of bound reference picture resources and is associated with the DPB slot index specified in `slotIndex`.
- If `slotIndex` is non-negative and `pPictureResource` is `NULL`, then the DPB slot with index `slotIndex` is [deactivated](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states) by this command.
- If `slotIndex` is negative and `pPictureResource` is not `NULL`, then the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) defined by the [VkVideoPictureResourceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoPictureResourceInfoKHR.html) structure pointed to by `pPictureResource` is added to the set of bound reference picture resources without an associated DPB slot. Such a picture resource **can** be subsequently used as a [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) to associate it with a DPB slot.
- If `slotIndex` is negative and `pPictureResource` is `NULL`, then the element is ignored.

> It is possible for multiple bound reference picture resources to be associated with the same DPB slot index, or for a single bound reference picture to refer to multiple separate reference pictures. For example, in case of an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile) with [interlaced frame support](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-interlaced-support) a single DPB slot can refer to two separate pictures for the top and bottom fields. Depending on the picture layout used by the [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile), the following special cases **may** arise:
>
> - If the picture layout is [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_INTERLACED\_INTERLEAVED\_LINES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html), then the top and bottom field pictures are physically co-located in the same video picture resource with even scanlines corresponding to the top field and odd scanlines corresponding to the bottom field, respectively.
> - If the picture layout is [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_INTERLACED\_SEPARATE\_PLANES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html), then the top and bottom field pictures are stored in separate video picture resources (in separate subregions of the same image layer, in separate layers of the same image, or in entirely separate images), hence two elements of [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html)::`pReferenceSlots` **can** contain the same `slotIndex` but specify different video picture resources in their `pPictureResource` members.

All non-negative `slotIndex` values specified in the elements of `pBeginInfo->pReferenceSlots` **must** identify DPB slots of the video session that are in the [active state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states) at the time this command is executed on the device.

> The application does not have to specify an entry in `pBeginInfo->pReferenceSlots` corresponding to all active DPB slots of the video session, but only for those which are intended to be used in the video coding scope. This way the application can avoid any potential runtime cost associated with binding the corresponding picture resources to the command buffer.

[Downsampled pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) are not bound by this command; the [downsampled reference storage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage) of the image subresources of the bound reference picture resources needs no binding of its own.

In case of a video encode session, the application is also responsible for providing information about the current [rate control state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-state) configured for the video session by including an instance of the [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure in the `pNext` chain of `pBeginInfo`. If no [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) is included, then the presence of an empty [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure is implied which indicates that the current [rate control mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-modes) is [VK\_VIDEO\_ENCODE\_RATE\_CONTROL\_MODE\_DEFAULT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagBitsKHR.html). The specified state **must** [match](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-state-matching) the effective rate control state configured for the video session at the time the recorded command is executed on the device.

> Including an instance of the [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure in the `pNext` chain of `pBeginInfo` does not change the rate control state configured for the video session, but only specifies the expected rate control state configured at the time the recorded command is executed on the device which allows the implementation to have information about the configured rate control state at command buffer recording time. In order to change the current rate control state of a video session, the application has to issue an appropriate [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) command as described in the [Video Coding Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding-control) and [Rate Control State](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-state) sections.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginVideoCodingKHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR, VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action, State

### Conditional Rendering

vkCmdBeginVideoCodingKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html)
