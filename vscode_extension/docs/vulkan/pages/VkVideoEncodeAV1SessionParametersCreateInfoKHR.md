[**VkVideoEncodeAV1SessionParametersCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1SessionParametersCreateInfoKHR.html) — Structure specifies AV1 encoder parameter set information

When a [video session parameters](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-session-parameters) object is created with the codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_AV1\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), the [VkVideoSessionParametersCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersCreateInfoKHR.html)::`pNext` chain **must** include a `VkVideoEncodeAV1SessionParametersCreateInfoKHR` structure specifying the contents of the object.

The `VkVideoEncodeAV1SessionParametersCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1SessionParametersCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const StdVideoAV1SequenceHeader* pStdSequenceHeader;
    const StdVideoEncodeAV1DecoderModelInfo* pStdDecoderModelInfo;
    uint32_t stdOperatingPointCount;
    const StdVideoEncodeAV1OperatingPointInfo* pStdOperatingPoints;
} VkVideoEncodeAV1SessionParametersCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pStdSequenceHeader` is a pointer to a `StdVideoAV1SequenceHeader` structure describing parameters of the [AV1 sequence header](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-sequence-header) entry to store in the created object.
- `pStdDecoderModelInfo` is `NULL` or a pointer to a `StdVideoEncodeAV1DecoderModelInfo` structure specifying the [AV1 decoder model information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-decoder-model-info) to store in the created object.
- `stdOperatingPointCount` is the number of elements in the `pStdOperatingPoints` array.
- `pStdOperatingPoints` is `NULL` or a pointer to an array of `stdOperatingPointCount` number of `StdVideoEncodeAV1OperatingPointInfo` structures specifying the [AV1 operating point information](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-operating-points) to store in the created object. Each element i specifies the parameter values corresponding to element i of the syntax elements defined in section 6.4 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).

### Valid Usage

- `pStdSequenceHeader->flags.film_grain_params_present` **must** be zero

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
