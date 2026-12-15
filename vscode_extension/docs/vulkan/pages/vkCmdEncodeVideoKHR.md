[**vkCmdEncodeVideoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html) — Launch video encode operations

To launch video encode operations, call:

```c
// Provided by VK_KHR_video_encode_queue
void vkCmdEncodeVideoKHR(
    VkCommandBuffer commandBuffer,
    const VkVideoEncodeInfoKHR* pEncodeInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pEncodeInfo` is a pointer to a [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html) structure specifying the parameters of the video encode operations.

## Description

Each call issues one or more video encode operations. The implicit parameter `opCount` corresponds to the number of video encode operations issued by the command. After calling this command, the [active query index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active-query-index) of each [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-operation-active) query is incremented by `opCount`.

Currently each call to this command results in the issue of a single video encode operation.

If the bound video session was created with [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_QUERIES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) and the `pNext` chain of `pEncodeInfo` includes a [VkVideoInlineQueryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoInlineQueryInfoKHR.html) structure with its `queryPool` member specifying a valid `VkQueryPool` handle, then this command will execute a query for each video encode operation issued by it.

Active Reference Picture Information

The list of [active reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-reference-pictures) used by a video encode operation is a list of image subregions used as the source of [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) data and related parameters, and is derived from the [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structures provided as the elements of the `pEncodeInfo->pReferenceSlots` array. For each element of `pEncodeInfo->pReferenceSlots`, one or more elements are added to the active reference picture list, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-codec-specific-semantics). Each element of this list contains the following information:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the reference picture.
- The [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) index the reference picture is associated with.
- The codec-specific reference information related to the reference picture.
- With the reference source [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_IMPLEMENTATION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html), the [downsampled reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-picture) stored in the [downsampled reference storage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage) of the image subresource used as the reference picture.

Reconstructed Picture Information

Information related to the optional [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) used by a video encode operation is derived from the [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure pointed to by `pEncodeInfo->pSetupReferenceSlot`, if not `NULL`, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-codec-specific-semantics), and consists of the following:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the reconstructed picture.
- The [DPB slot](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot) index to use for picture reconstruction.
- The codec-specific reference information related to the reconstructed picture.
- With the reference source [VK\_VIDEO\_ENCODE\_DOWNSAMPLED\_REFERENCE\_SOURCE\_IMPLEMENTATION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledReferenceSourceFlagBitsNV.html), the [downsampled reference storage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-storage) of the image subresource used as the reconstructed picture, which receives its [downsampled reference pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-reference-picture).

Specifying a valid [VkVideoReferenceSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoReferenceSlotInfoKHR.html) structure in `pEncodeInfo->pSetupReferenceSlot` is always required, unless the video session was created with [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxDpbSlots` equal to zero. However, the DPB slot identified by `pEncodeInfo->pSetupReferenceSlot->slotIndex` is only [activated](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb-slot-states) with the [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) specified in `pEncodeInfo->pSetupReferenceSlot->pPictureResource` if reference picture setup is requested according to the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-codec-specific-semantics).

If reconstructed picture information is specified, but reference picture setup is not requested, according to the codec-specific semantics, the contents of the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) corresponding to the reconstructed picture will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) after the video encode operation.

> Some implementations may always output the reconstructed picture or use it as temporary storage during the video encode operation even when the reconstructed picture is not marked for future reference.

Encode Input Picture Information

Information related to the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) used by a video encode operation is derived from `pEncodeInfo->srcPictureResource` and any codec-specific parameters provided in the `pEncodeInfo->pNext` chain, as defined by the [codec-specific semantics](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-codec-specific-semantics), and consists of the following:

- The image subregion within the image subresource [referred](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-image-subresource-reference) to by the [video picture resource](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-picture-resources) used as the encode input picture.
- The codec-specific picture information related to the encoded picture.
- The [downsampled encode input pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-input-picture), one for each downsample factor of the video session, if a [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html) structure is included in the `pNext` chain of `pEncodeInfo`.

Several limiting values are defined below that are referenced by the relevant valid usage statements of this command.

- Let `uint32_t activeReferencePictureCount` be the size of the list of active reference pictures used by the video encode operation. Unless otherwise defined, `activeReferencePictureCount` is set to the value of `pEncodeInfo->referenceSlotCount`.
- Let `VkOffset2D codedOffsetGranularity` be the minimum alignment requirement for the coded offset of video picture resources. Unless otherwise defined, the value of the `x` and `y` members of `codedOffsetGranularity` are `0`.
- Let `uint32_t dpbFrameUseCount[]` be an array of size `maxDpbSlots`, where `maxDpbSlots` is the [VkVideoSessionCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateInfoKHR.html)::`maxDpbSlots` the bound video session was created with, with each element indicating the number of times a frame associated with the corresponding DPB slot index is referred to by the video coding operation. Let the initial value of each element of the array be `0`.

  - If `pEncodeInfo->pSetupReferenceSlot` is not `NULL`, then `dpbFrameUseCount[i]` is incremented by one, where `i` equals `pEncodeInfo->pSetupReferenceSlot->slotIndex`.
  - For each element of `pEncodeInfo->pReferenceSlots`, `dpbFrameUseCount[i]` is incremented by one, where `i` equals the `slotIndex` member of the corresponding element.
- If there is a bound video session parameters object created with [VK\_VIDEO\_SESSION\_PARAMETERS\_CREATE\_QUANTIZATION\_MAP\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateFlagBitsKHR.html), then let `VkExtent2D quantizationMapTexelSize` be the [quantization map texel size](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-map-texel-size) the bound video session parameters object was created with.
- Let `VkVideoPictureResourceInfoKHR specifiedDownsampledPictures[]` be the list of [downsampled encode input pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-input-picture) specified to the video encode operation: the elements of the `pDownsampledInputPictures` member of the [VkVideoEncodeDownsampledPicturesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPicturesInfoNV.html) structure included in the `pNext` chain of `pEncodeInfo`, if any. Its elements are in increasing order of downsample factor: the element with index `0` has the smallest downsample factor set in `downsampleFactors`, the element with index `1` the next larger one, and so on.
- Let `VkExtent2D maxCodingBlockSize` be the maximum codec-specific coding block size that **may** be used by the video encode operation.

  - If the bound video session object was created with an [H.264 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-profile), then let `maxCodingBlockSize` be equal to the size of an H.264 macroblock, i.e. `{16,16}`.
  - If the bound video session object was created with an [H.265 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile), then let `maxCodingBlockSize` be equal to the maximum H.265 coding block size that **may** be used by the video encode operation derived as the maximum of the CTB sizes corresponding to the [VkVideoEncodeH265CtbSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CtbSizeFlagBitsKHR.html) bits set in [VkVideoEncodeH265CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265CapabilitiesKHR.html)::`ctbSizes`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the video profile the bound video session was created with.
  - If the bound video session object was created with an [AV1 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile), then let `maxCodingBlockSize` be equal to the maximum AV1 superblock size that **may** be used by the video encode operation derived as the maximum of the superblock sizes corresponding to the [VkVideoEncodeAV1SuperblockSizeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1SuperblockSizeFlagBitsKHR.html) bits set in [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`superblockSizes`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the video profile the bound video session was created with.
  - Otherwise, `maxCodingBlockSize` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
- If `maxCodingBlockSize` is defined, then let `VkExtent2D minCodingBlockExtent` be the coded extent of the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) expressed in terms of codec-specific coding blocks, assuming the maximum size of such coding blocks, as defined by `maxCodingBlockSize`, calculated from the value of the `codedExtent` member of `pEncodeInfo->srcPictureResource` as follows:

  - `minCodingBlockExtent.width` = (`codedExtent.width`\
    `maxCodingBlockSize.width` - 1) / `maxCodingBlockSize.width`
  - `minCodingBlockExtent.height` = (`codedExtent.height`\
    `maxCodingBlockSize.height` - 1) / `maxCodingBlockSize.height`
- If the bound video session object was created with an [H.264 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-profile), then:

  - Let `StdVideoH264PictureType h264PictureType` be the picture type of the encoded picture set to the value of `pStdPictureInfo->primary_pic_type` specified in the [VkVideoEncodeH264PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264PictureInfoKHR.html) structure included in the `pEncodeInfo->pNext` chain.
  - Let `StdVideoH264PictureType h264L0PictureTypes[]` and `StdVideoH264PictureType h264L1PictureTypes[]` be the picture types of the reference pictures in the L0 and L1 reference lists, respectively. If `pStdPictureInfo->pRefLists` specified in the [VkVideoEncodeH264PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264PictureInfoKHR.html) structure included in the `pEncodeInfo->pNext` chain is not `NULL`, then for each reference index specified in the elements of the `pStdPictureInfo->pRefLists->RefPicList0` and `pStdPictureInfo->pRefLists->RefPicList1` arrays, if the reference index is not `STD_VIDEO_H264_NO_REFERENCE_PICTURE`, `pStdReferenceInfo->primary_pic_type` is added to `h264L0PictureTypes` or `h264L1PictureTypes`, respectively, where `pStdReferenceInfo` is the member of the [VkVideoEncodeH264DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264DpbSlotInfoKHR.html) structure included in the `pNext` chain of the element of `pEncodeInfo->pReferenceSlots` for which `slotIndex` equals the reference index in question.
- If the bound video session was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) and with the [intra refresh mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-modes) [VK\_VIDEO\_ENCODE\_INTRA\_REFRESH\_MODE\_PER\_PICTURE\_PARTITION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html), `pEncodeInfo->flags` includes [VK\_VIDEO\_ENCODE\_INTRA\_REFRESH\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagBitsKHR.html), and the `pNext` chain of `pEncodeInfo` includes a [VkVideoEncodeIntraRefreshInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshInfoKHR.html) structure, then let `uint32_t intraRefreshH264SliceIndex` be the [intra refresh index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-index) specified in [VkVideoEncodeIntraRefreshInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshInfoKHR.html)::`intraRefreshIndex`. Otherwise `intraRefreshH264SliceIndex` is not defined.
- If the bound video session object was created with an [H.265 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile), then:

  - Let `StdVideoH265PictureType h265PictureType` be the picture type of the encoded picture set to the value of `pStdPictureInfo->pic_type` specified in the [VkVideoEncodeH265PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265PictureInfoKHR.html) structure included in the `pEncodeInfo->pNext` chain.
  - Let `StdVideoH265PictureType h265L0PictureTypes[]` and `StdVideoH265PictureType h265L1PictureTypes[]` be the picture types of the reference pictures in the L0 and L1 reference lists, respectively. If `pStdPictureInfo->pRefLists` specified in the [VkVideoEncodeH265PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265PictureInfoKHR.html) structure included in the `pEncodeInfo->pNext` chain is not `NULL`, then for each reference index specified in the elements of the `pStdPictureInfo->pRefLists->RefPicList0` and `pStdPictureInfo->pRefLists->RefPicList1` arrays, if the reference index is not `STD_VIDEO_H265_NO_REFERENCE_PICTURE`, `pStdReferenceInfo->pic_type` is added to `h265L0PictureTypes` or `h265L1PictureTypes`, respectively, where `pStdReferenceInfo` is the member of the [VkVideoEncodeH265DpbSlotInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265DpbSlotInfoKHR.html) structure included in the `pNext` chain of the element of `pEncodeInfo->pReferenceSlots` for which `slotIndex` equals the reference index in question.
- If the bound video session was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H265\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html) and with the [intra refresh mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-modes) [VK\_VIDEO\_ENCODE\_INTRA\_REFRESH\_MODE\_PER\_PICTURE\_PARTITION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshModeFlagBitsKHR.html), `pEncodeInfo->flags` includes [VK\_VIDEO\_ENCODE\_INTRA\_REFRESH\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagBitsKHR.html), and the `pNext` chain of `pEncodeInfo` includes a [VkVideoEncodeIntraRefreshInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshInfoKHR.html) structure, then let `uint32_t intraRefreshH265SliceSegmentIndex` be the [intra refresh index](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-intra-refresh-index) specified in [VkVideoEncodeIntraRefreshInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeIntraRefreshInfoKHR.html)::`intraRefreshIndex`. Otherwise `intraRefreshH265SliceSegmentIndex` is not defined.
- If the bound video session object was created with an [AV1 encode profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile), then:

  - If the `primaryReferenceCdfOnly` member of the [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html) structure included in the `pEncodeInfo->pNext` chain is set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then let `int32_t cdfOnlyReferenceIndex` be the value of [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)::`pStdPictureInfo->primary_ref_frame`.
  - Otherwise let `int32_t cdfOnlyReferenceIndex` be `-1`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Inside
- **Supported Queue Types** VK\_QUEUE\_VIDEO\_ENCODE\_BIT\_KHR
- **Command Type** Action

### Conditional Rendering

vkCmdEncodeVideoKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)
