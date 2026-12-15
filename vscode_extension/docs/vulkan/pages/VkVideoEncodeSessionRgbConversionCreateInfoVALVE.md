[**VkVideoEncodeSessionRgbConversionCreateInfoVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionRgbConversionCreateInfoVALVE.html) — Structure specifying video encode RGB conversion parameters for a video session

The `VkVideoEncodeSessionRgbConversionCreateInfoVALVE` structure is defined as:

```c
// Provided by VK_VALVE_video_encode_rgb_conversion
typedef struct VkVideoEncodeSessionRgbConversionCreateInfoVALVE {
    VkStructureType sType;
    const void* pNext;
    VkVideoEncodeRgbModelConversionFlagBitsVALVE rgbModel;
    VkVideoEncodeRgbRangeCompressionFlagBitsVALVE rgbRange;
    VkVideoEncodeRgbChromaOffsetFlagBitsVALVE xChromaOffset;
    VkVideoEncodeRgbChromaOffsetFlagBitsVALVE yChromaOffset;
} VkVideoEncodeSessionRgbConversionCreateInfoVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rgbModel` is the used [R′G′B′ model conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rgb-conversion-model-conversion) for the R′G′B′ conversion.
- `rgbRange` is the used [R′G′B′ range compression](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rgb-conversion-range-compression) for the R′G′B′ conversion.
- `xChromaOffset` describes the output location of downsampled chroma components in the x dimension for the R′G′B′ conversion.
- `yChromaOffset` describes the output location of downsampled chroma components in the y dimension for the R′G′B′ conversion.

### Valid Usage

- `rgbModel` **must** only be a bit set in [VkVideoEncodeRgbConversionCapabilitiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html)::`rgbModels` as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `VkVideoEncodeRgbConversionCapabilitiesVALVE` in the `pNext` chain of `VkVideoCapabilitiesKHR` with the given `pVideoProfile`
- `rgbRange` **must** only be a bit set in [VkVideoEncodeRgbConversionCapabilitiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html)::`rgbRanges` as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `VkVideoEncodeRgbConversionCapabilitiesVALVE` in the `pNext` chain of `VkVideoCapabilitiesKHR` with the given `pVideoProfile`
- `xChromaOffset` **must** only be a bit set in [VkVideoEncodeRgbConversionCapabilitiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html)::`xChromaOffsets` as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `VkVideoEncodeRgbConversionCapabilitiesVALVE` in the `pNext` chain of `VkVideoCapabilitiesKHR` with the given `pVideoProfile`
- `yChromaOffset` **must** only be a bit set in [VkVideoEncodeRgbConversionCapabilitiesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbConversionCapabilitiesVALVE.html)::`yChromaOffsets` as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `VkVideoEncodeRgbConversionCapabilitiesVALVE` in the `pNext` chain of `VkVideoCapabilitiesKHR` with the given `pVideoProfile`

## See Also

[VK\_VALVE\_video\_encode\_rgb\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_video_encode_rgb_conversion.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeRgbChromaOffsetFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbChromaOffsetFlagBitsVALVE.html), [VkVideoEncodeRgbModelConversionFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbModelConversionFlagBitsVALVE.html), [VkVideoEncodeRgbRangeCompressionFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html)
