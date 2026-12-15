[**VkVideoEncodeRgbRangeCompressionFlagBitsVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html) — Range compression operation to perform for encode rgb conversion

The video encode R′G′B′ range compression to be applied to color component values of the [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) before video coding is defined by the `rgbRange` member of the [VkVideoEncodeSessionRgbConversionCreateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionRgbConversionCreateInfoVALVE.html) structure.

The [VkVideoEncodeRgbRangeCompressionFlagBitsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html) enum describes whether color components are encoded using the full range of numerical values or whether values are reserved for headroom and foot room:

```c
// Provided by VK_VALVE_video_encode_rgb_conversion
typedef enum VkVideoEncodeRgbRangeCompressionFlagBitsVALVE {
    VK_VIDEO_ENCODE_RGB_RANGE_COMPRESSION_FULL_RANGE_BIT_VALVE = 0x00000001,
    VK_VIDEO_ENCODE_RGB_RANGE_COMPRESSION_NARROW_RANGE_BIT_VALVE = 0x00000002,
} VkVideoEncodeRgbRangeCompressionFlagBitsVALVE;
```

## Description

- [VK\_VIDEO\_ENCODE\_RGB\_RANGE\_COMPRESSION\_FULL\_RANGE\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html) specifies the following transformations are applied:

  `\begin{aligned} Y' &= C'_{rgba}[G] \\ C_B &= C'_{rgba}[B] - {{2^{(n-1)}}\over{(2^n) - 1}} \\ C_R &= C'_{rgba}[R] - {{2^{(n-1)}}\over{(2^n) - 1}} \end{aligned}`

  > These formulae correspond to the “full range” encoding in the “Quantization schemes” chapter of the [Khronos Data Format Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#data-format).
  >
  > Should any future amendments be made to the ITU specifications from which these equations are derived, the formulae used by Vulkan **may** also be updated to maintain parity.
- [VK\_VIDEO\_ENCODE\_RGB\_RANGE\_COMPRESSION\_NARROW\_RANGE\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagBitsVALVE.html) specifies the following transformations are applied:

  `\begin{aligned} Y' &= {{C'_{rgba}[G] \times (2^n-1) - 16\times 2^{n-8}}\over{219\times 2^{n-8}}} \\ C_B &= {{C'_{rgba}[B] \times \left(2^n-1\right) - 128\times 2^{n-8}}\over{224\times 2^{n-8}}} \\ C_R &= {{C'_{rgba}[R] \times \left(2^n-1\right) - 128\times 2^{n-8}}\over{224\times 2^{n-8}}} \end{aligned}`

  > These formulae correspond to the “narrow range” encoding in the “Quantization schemes” chapter of the [Khronos Data Format Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#data-format).
  >
  > Unlike [sampler Y′CBCR range expansion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-sampler-YCbCr-conversion-rangeexpand), no precision guarantees are made for video encode R′G′B′ range compression.
- *n* is the bit-depth of the components in the bound video session’s `pictureFormat`.

> Video encode R′G′B′ range compression transformations have the inverse definition of the [sampler Y′CBCR range expansion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-sampler-YCbCr-conversion-rangeexpand) transformations.

## See Also

[VK\_VALVE\_video\_encode\_rgb\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_video_encode_rgb_conversion.html), [VkVideoEncodeRgbRangeCompressionFlagsVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRgbRangeCompressionFlagsVALVE.html), [VkVideoEncodeSessionRgbConversionCreateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionRgbConversionCreateInfoVALVE.html)
