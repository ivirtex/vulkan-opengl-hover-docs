[**VkVideoEncodeProfileRgbConversionInfoVALVE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeProfileRgbConversionInfoVALVE.html) — Structure describing video encode RGB conversion for a video profile

A video profile supporting video encode R′G′B′ conversion is specified by a `pVideoProfile->videoCodecOperation` specifying an encode operation and including a `VkVideoEncodeProfileRgbConversionInfoVALVE` structure in the `pNext` chain of the [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structure and enabling `performEncodeRgbConversion`.

The `VkVideoEncodeProfileRgbConversionInfoVALVE` structure is defined as:

```c
// Provided by VK_VALVE_video_encode_rgb_conversion
typedef struct VkVideoEncodeProfileRgbConversionInfoVALVE {
    VkStructureType sType;
    const void* pNext;
    VkBool32 performEncodeRgbConversion;
} VkVideoEncodeProfileRgbConversionInfoVALVE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `performEncodeRgbConversion` is a boolean value indicating whether video encode R′G′B′ conversion will be used for the encode operation.

## See Also

[VK\_VALVE\_video\_encode\_rgb\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_video_encode_rgb_conversion.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
