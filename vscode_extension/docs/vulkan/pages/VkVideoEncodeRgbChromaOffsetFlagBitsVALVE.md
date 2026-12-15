[**VkVideoEncodeRgbChromaOffsetFlagBitsVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) — Position of downsampled chroma samples for encode RGB conversion

The model-converted values are chroma subsampled and quantized, according to the `chromaSubsampling`, `lumaBitDepth` and `chromaBitDepth` values specified by the bound video session.

The [VkVideoEncodeRgbChromaOffsetFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) enum defines the location of downsampled chroma component samples relative to the luma samples for video encode R′G′B′ conversion, and is defined as:

```c
// Provided by VK_VALVE_video_encode_rgb_conversion
typedef enum VkVideoEncodeRgbChromaOffsetFlagBitsVALVE {
    VK_VIDEO_ENCODE_RGB_CHROMA_OFFSET_COSITED_EVEN_BIT_VALVE = 0x00000001,
    VK_VIDEO_ENCODE_RGB_CHROMA_OFFSET_MIDPOINT_BIT_VALVE = 0x00000002,
} VkVideoEncodeRgbChromaOffsetFlagBitsVALVE;
```

## Description

- [VK\_VIDEO\_ENCODE\_RGB\_CHROMA\_OFFSET\_COSITED\_EVEN\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) specifies that downsampled chroma samples are aligned with luma samples with even coordinates.
- [VK\_VIDEO\_ENCODE\_RGB\_CHROMA\_OFFSET\_MIDPOINT\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) specifies that downsampled chroma samples are located half way between each even luma sample and the nearest higher odd luma sample.

The output location of downsampled chroma components is specified by the `xChromaOffset` and `yChromaOffset` values of the [VkVideoEncodeSessionRgbConversionCreateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionRgbConversionCreateInfoVALVE.html) structure:

Chroma subsampling is described in more detail in the [Chroma Reconstruction](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-chroma-reconstruction) section.

## See Also

[VK\_VALVE\_video\_encode\_rgb\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_video_encode_rgb_conversion.html), [VkVideoEncodeRgbChromaOffsetFlagsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagsVALVE.html), [VkVideoEncodeSessionRgbConversionCreateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionRgbConversionCreateInfoVALVE.html)
