[**VkVideoEncodeAV1PredictionModeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PredictionModeKHR.html) — AV1 encode prediction mode

Possible AV1 encode prediction modes are as follows:

```c
// Provided by VK_KHR_video_encode_av1
typedef enum VkVideoEncodeAV1PredictionModeKHR {
    VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_INTRA_ONLY_KHR = 0,
    VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_SINGLE_REFERENCE_KHR = 1,
    VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_UNIDIRECTIONAL_COMPOUND_KHR = 2,
    VK_VIDEO_ENCODE_AV1_PREDICTION_MODE_BIDIRECTIONAL_COMPOUND_KHR = 3,
} VkVideoEncodeAV1PredictionModeKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_AV1\_PREDICTION\_MODE\_INTRA\_ONLY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PredictionModeKHR.html) specifies the use of *intra-only prediction mode*, used when encoding AV1 frames of type `STD_VIDEO_AV1_FRAME_TYPE_KEY` or `STD_VIDEO_AV1_FRAME_TYPE_INTRA_ONLY`.
- [VK\_VIDEO\_ENCODE\_AV1\_PREDICTION\_MODE\_SINGLE\_REFERENCE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PredictionModeKHR.html) specifies the use of *single reference prediction mode*, used when encoding AV1 frames of type `STD_VIDEO_AV1_FRAME_TYPE_INTER` or `STD_VIDEO_AV1_FRAME_TYPE_SWITCH` with `reference_select`, as defined in section 6.8.23 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), equal to 0. When using this prediction mode, the application **must** specify a reference picture for at least one [AV1 reference name](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) in [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)::`referenceNameSlotIndices` that is supported by the implementation, as reported in [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`singleReferenceNameMask`.
- [VK\_VIDEO\_ENCODE\_AV1\_PREDICTION\_MODE\_UNIDIRECTIONAL\_COMPOUND\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PredictionModeKHR.html) specifies the use of *unidirectional compound prediction mode*, used when encoding AV1 frames of type `STD_VIDEO_AV1_FRAME_TYPE_INTER` or `STD_VIDEO_AV1_FRAME_TYPE_SWITCH` with `reference_select`, as defined in section 6.8.23 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), equal to 1, and both [reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) used for prediction are from the same reference frame group, as defined in section 6.10.24 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1). When using this prediction mode, the application **must** specify a reference picture for at least two [AV1 reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) in [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)::`referenceNameSlotIndices` that is supported by the implementation, as reported in [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`unidirectionalCompoundReferenceNameMask`, where those two reference names are one of the allowed pairs of reference names, as defined in section 5.11.25 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), listed below:

  - `LAST_FRAME` and `LAST2_FRAME`,
  - `LAST_FRAME` and `LAST3_FRAME`,
  - `LAST_FRAME` and `GOLDEN_FRAME`, or
  - `BWDREF_FRAME` and `ALTREF_FRAME`.
- [VK\_VIDEO\_ENCODE\_AV1\_PREDICTION\_MODE\_BIDIRECTIONAL\_COMPOUND\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PredictionModeKHR.html) specifies the use of *bidirectional compound prediction mode*, used when encoding AV1 frames of type `STD_VIDEO_AV1_FRAME_TYPE_INTER` or `STD_VIDEO_AV1_FRAME_TYPE_SWITCH` with `reference_select`, as defined in section 6.8.23 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), equal to 1, and the two [reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) used for prediction are from different reference frame groups, as defined in section 6.10.24 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1). When using this prediction mode, the application **must** specify a reference picture for at least one [AV1 reference name](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) from each reference frame group in [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)::`referenceNameSlotIndices` that is supported by the implementation, as reported in [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`bidirectionalCompoundReferenceNameMask`.

The effective prediction mode used to encode individual AV1 mode info blocks **may** use simpler prediction modes than the one set by the application for the frame, as allowed by the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1), in particular:

- Frames encoded with single reference prediction mode **may** contain mode info blocks encoded with intra-only prediction mode.
- Frames encoded with unidirectional compound prediction mode **may** contain mode info blocks encoded with intra-only or single reference prediction mode.
- Frames encoded with bidirectional compound prediction mode **may** contain mode info blocks encoded with intra-only, single reference, or unidirectional compound prediction mode.

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)
