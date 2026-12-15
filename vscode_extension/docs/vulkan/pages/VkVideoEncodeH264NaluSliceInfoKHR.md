[**VkVideoEncodeH264NaluSliceInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264NaluSliceInfoKHR.html) — Structure specifies H.264 encode slice NALU parameters

The [VkVideoEncodeH264NaluSliceInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264NaluSliceInfoKHR.html) structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264NaluSliceInfoKHR {
    VkStructureType sType;
    const void* pNext;
    int32_t constantQp;
    const StdVideoEncodeH264SliceHeader* pStdSliceHeader;
} VkVideoEncodeH264NaluSliceInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `constantQp` is the QP to use for the slice if the current [rate control mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-modes) configured for the video session is [VK\_VIDEO\_ENCODE\_RATE\_CONTROL\_MODE\_DISABLED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagBitsKHR.html).
- `pStdSliceHeader` is a pointer to a `StdVideoEncodeH264SliceHeader` structure specifying [H.264 slice header parameters](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-slice-header-params) for the slice.

## Description

Std Slice Header Parameters

The members of the `StdVideoEncodeH264SliceHeader` structure pointed to by `pStdSliceHeader` are interpreted as follows:

- `flags.reserved` and `reserved1` are used only for padding purposes and are otherwise ignored;
- if `pWeightTable` is not `NULL`, then it is a pointer to a `StdVideoEncodeH264WeightTable` that is interpreted as follows:

  - `flags.reserved` is used only for padding purposes and is otherwise ignored;
  - all other members of `StdVideoEncodeH264WeightTable` are interpreted as defined in section 7.4.3.2 of the [ITU-T H.264 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#itu-t-h264);
- all other members are interpreted as defined in section 7.4.3 of the [ITU-T H.264 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#itu-t-h264).

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeH264PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264PictureInfoKHR.html)
