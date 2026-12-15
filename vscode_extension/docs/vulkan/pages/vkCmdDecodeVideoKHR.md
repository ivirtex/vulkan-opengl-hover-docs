[**vkCmdDecodeVideoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecodeVideoKHR.html) — Launch a video decode operation

To launch video decode operations, call:

```c
// Provided by VK_KHR_video_decode_queue
void vkCmdDecodeVideoKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoDecodeInfoKHR* pDecodeInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pDecodeInfo` is a pointer to a [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html) structure specifying the parameters of the video decode operations.

## Description

Each call issues one or more video decode operations. The implicit parameter `opCount` corresponds to the number of video decode operations issued by the command. After calling this command, the [active query index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active-query-index) of each [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active) query is incremented by `opCount`.

Currently each call to this command results in the issue of a single video decode operation.

If the bound video session was created with [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_QUERIES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) and the `pNext` chain of `pDecodeInfo` includes a [VkVideoInlineQueryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoInlineQueryInfoKHR.html) structure with its `queryPool` member specifying a valid `VkQueryPool` handle, then this command will execute a query for each video decode operation issued by it.

Active Reference Picture Information

The list of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) used by a video decode operation is a list of image subregions used as the source of [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) data and related parameters, and is derived from the [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structures provided as the elements of the `pDecodeInfo->pReferenceSlots` array. For each element of `pDecodeInfo->pReferenceSlots`, one or more elements are added to the active reference picture list, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-codec-specific-semantics). Each element of this list contains the following information:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the reference picture.
- The [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) index the reference picture is associated with.
- The codec-specific reference information related to the reference picture.

Reconstructed Picture Information

Information related to the optional [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) used by a video decode operation is derived from the [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure pointed to by `pDecodeInfo->pSetupReferenceSlot`, if not `NULL`, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-codec-specific-semantics), and consists of the following:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the reconstructed picture.
- The [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) index to use for picture reconstruction.
- The codec-specific reference information related to the reconstructed picture.

Specifying a valid [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure in `pDecodeInfo->pSetupReferenceSlot` is always required, unless the video session was created with [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxDpbSlots` equal to zero. However, the DPB slot identified by `pDecodeInfo->pSetupReferenceSlot->slotIndex` is only [activated](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states) with the [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) specified in `pDecodeInfo->pSetupReferenceSlot->pPictureResource` if reference picture setup is requested according to the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-codec-specific-semantics).

If reconstructed picture information is specified, and `pDecodeInfo->pSetupReferenceSlot->pPictureResource` refers to a [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) different than that of the [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture), but reference picture setup is not requested, the contents of the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) corresponding to the reconstructed picture will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) after the video decode operation.

> Some implementations may always output the reconstructed picture or use it as temporary storage during the video decode operation even when the reconstructed picture is not marked for future reference.

Decode Output Picture Information

Information related to the [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture) used by a video decode operation is derived from `pDecodeInfo->dstPictureResource` and any codec-specific parameters provided in the `pDecodeInfo->pNext` chain, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-codec-specific-semantics), and consists of the following:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the decode output picture.
- The codec-specific picture information related to the decode output picture.

Several limiting values are defined below that are referenced by the relevant valid usage statements of this command.

- Let `uint32_t activeReferencePictureCount` be the size of the list of active reference pictures used by the video decode operation. Unless otherwise defined, `activeReferencePictureCount` is set to the value of `pDecodeInfo->referenceSlotCount`.

  - If the bound video session was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile), then let `activeReferencePictureCount` be the value of `pDecodeInfo->referenceSlotCount` plus the number of elements of the `pDecodeInfo->pReferenceSlots` array that have a [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure included in their `pNext` chain with both `pStdReferenceInfo->flags.top_field_flag` and `pStdReferenceInfo->flags.bottom_field_flag` set.

    > This means that the elements of `pDecodeInfo->pReferenceSlots` that include both a top and bottom field reference are counted as two separate active reference pictures, as described in the [active reference picture list construction rules for H.264 decode operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-active-reference-picture-info).
- Let `VkOffset2D codedOffsetGranularity` be the minimum alignment requirement for the coded offset of video picture resources. Unless otherwise defined, the value of the `x` and `y` members of `codedOffsetGranularity` are `0`.

  - If the bound video session was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile) with a [VkVideoDecodeH264ProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264ProfileInfoKHR.html)::`pictureLayout` of [VK\_VIDEO\_DECODE\_H264\_PICTURE\_LAYOUT\_INTERLACED\_SEPARATE\_PLANES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264PictureLayoutFlagBitsKHR.html), then `codedOffsetGranularity` is equal to [VkVideoDecodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264CapabilitiesKHR.html)::`fieldOffsetGranularity`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for that video profile.
- Let `uint32_t dpbFrameUseCount[]` be an array of size `maxDpbSlots`, where `maxDpbSlots` is the [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxDpbSlots` the bound video session was created with, with each element indicating the number of times a frame associated with the corresponding DPB slot index is referred to by the video coding operation. Let the initial value of each element of the array be `0`.

  - If `pDecodeInfo->pSetupReferenceSlot` is not `NULL`, then `dpbFrameUseCount[i]` is incremented by one, where `i` equals `pDecodeInfo->pSetupReferenceSlot->slotIndex`. If the bound video session object was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile), then `dpbFrameUseCount[i]` is decremented by one if either `pStdReferenceInfo->flags.top_field_flag` or `pStdReferenceInfo->flags.bottom_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pDecodeInfo->pSetupReferenceSlot->pNext` chain.
  - For each element of `pDecodeInfo->pReferenceSlots`, `dpbFrameUseCount[i]` is incremented by one, where `i` equals the `slotIndex` member of the corresponding element. If the bound video session object was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile), then `dpbFrameUseCount[i]` is decremented by one if either `pStdReferenceInfo->flags.top_field_flag` or `pStdReferenceInfo->flags.bottom_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pNext` chain of the corresponding element of `pDecodeInfo->pReferenceSlots`.
- Let `uint32_t dpbTopFieldUseCount[]` and `uint32_t dpbBottomFieldUseCount[]` be arrays of size `maxDpbSlots`, where `maxDpbSlots` is the [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxDpbSlots` the bound video session was created with, with each element indicating the number of times the top field or the bottom field, respectively, associated with the corresponding DPB slot index is referred to by the video coding operation. Let the initial value of each element of the arrays be `0`.

  - If the bound video session object was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile) and `pDecodeInfo->pSetupReferenceSlot` is not `NULL`, then perform the following:

    - If `pStdReferenceInfo->flags.top_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pDecodeInfo->pSetupReferenceSlot->pNext` chain, then `dpbTopFieldUseCount[i]` is incremented by one, where `i` equals `pDecodeInfo->pSetupReferenceSlot->slotIndex`.
    - If `pStdReferenceInfo->flags.bottom_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pDecodeInfo->pSetupReferenceSlot->pNext` chain, then `dpbBottomFieldUseCount[i]` is incremented by one, where `i` equals `pDecodeInfo->pSetupReferenceSlot->slotIndex`.
  - If the bound video session object was created with an [H.264 decode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-h264-profile), then perform the following for each element of `pDecodeInfo->pReferenceSlots`:

    - If `pStdReferenceInfo->flags.top_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pNext` chain of the element, then `dpbTopFieldUseCount[i]` is incremented by one, where `i` equals the `slotIndex` member of the element.
    - If `pStdReferenceInfo->flags.bottom_field_flag` is set in the [VkVideoDecodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeH264DpbSlotInfoKHR.html) structure in the `pNext` chain of the element, then `dpbBottomFieldUseCount[i]` is incremented by one, where `i` equals the `slotIndex` member of the element.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecodeVideoKHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Inside
- **Supported Queue Types** VK\_QUEUE\_VIDEO\_DECODE\_BIT\_KHR
- **Command Type** Action

### Conditional Rendering

vkCmdDecodeVideoKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_video\_decode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_queue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html)
