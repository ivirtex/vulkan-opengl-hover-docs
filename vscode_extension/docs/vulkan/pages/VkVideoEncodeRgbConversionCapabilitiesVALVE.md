[**VkVideoEncodeRgbConversionCapabilitiesVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html) — Structure describing video encode rgb conversion capabilities for a video profile

When calling [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `pVideoProfile->videoCodecOperation` specifying an encode operation, the [VkVideoEncodeRgbConversionCapabilitiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html) structure **can** be included in the `pNext` chain of the [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html) structure to retrieve capabilities specific to video encode R′G′B′ conversion.

The `VkVideoEncodeRgbConversionCapabilitiesVALVE` structure is defined as:

```c
// Provided by VK_VALVE_video_encode_rgb_conversion
typedef struct VkVideoEncodeRgbConversionCapabilitiesVALVE {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeRgbModelConversionFlagsVALVE rgbModels;
    VkVideoEncodeRgbRangeCompressionFlagsVALVE rgbRanges;
    VkVideoEncodeRgbChromaOffsetFlagsVALVE xChromaOffsets;
    VkVideoEncodeRgbChromaOffsetFlagsVALVE yChromaOffsets;
} VkVideoEncodeRgbConversionCapabilitiesVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rgbModels` is a bitmask of [VkVideoEncodeRgbModelConversionFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbModelConversionFlagBitsVALVE.html) describing supported [model conversions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rgb-conversion-model-conversion) for video encode R′G′B′ conversion.
- `rgbRanges` is a bitmask of [VkVideoEncodeRgbRangeCompressionFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html) describing supported [range compressions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rgb-conversion-range-compression) for video encode R′G′B′ conversion.
- `xChromaOffsets` is a bitmask of [VkVideoEncodeRgbChromaOffsetFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) describing supported offsets of the output location of the downsampled chroma component on the X axis for video encode R′G′B′ conversion.
- `yChromaOffsets` is a bitmask of [VkVideoEncodeRgbChromaOffsetFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html) describing supported offsets of the output location of the downsampled chroma component on the Y axis for video encode R′G′B′ conversion.

## See Also

[VK\_VALVE\_video\_encode\_rgb\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_video_encode_rgb_conversion.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeRgbChromaOffsetFlagsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagsVALVE.html), [VkVideoEncodeRgbModelConversionFlagsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbModelConversionFlagsVALVE.html), [VkVideoEncodeRgbRangeCompressionFlagsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagsVALVE.html)
