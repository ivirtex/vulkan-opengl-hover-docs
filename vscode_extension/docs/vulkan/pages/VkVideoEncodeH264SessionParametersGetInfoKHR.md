[**VkVideoEncodeH264SessionParametersGetInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264SessionParametersGetInfoKHR.html) — Structure specifying parameters for retrieving encoded H.264 parameter set data

The `VkVideoEncodeH264SessionParametersGetInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264SessionParametersGetInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 writeStdSPS;
    VkBool32 writeStdPPS;
    uint32_t stdSPSId;
    uint32_t stdPPSId;
} VkVideoEncodeH264SessionParametersGetInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `writeStdSPS` indicates whether the encoded [H.264 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-sps) identified by `stdSPSId` is requested to be retrieved.
- `writeStdPPS` indicates whether the encoded [H.264 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-pps) identified by the pair constructed from `stdSPSId` and `stdPPSId` is requested to be retrieved.
- `stdSPSId` specifies the H.264 sequence parameter set ID used to identify the retrieved H.264 sequence and/or picture parameter set(s).
- `stdPPSId` specifies the H.264 picture parameter set ID used to identify the retrieved H.264 picture parameter set when `writeStdPPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

## Description

When this structure is specified in the `pNext` chain of the [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html) structure passed to [vkGetEncodedVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEncodedVideoSessionParametersKHR.html), the command will write encoded parameter data to the output buffer in the following order:

1. The [H.264 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-sps) identified by `stdSPSId`, if `writeStdSPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
2. The [H.264 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-pps) identified by the pair constructed from `stdSPSId` and `stdPPSId`, if `writeStdPPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

### Valid Usage

- At least one of `writeStdSPS` and `writeStdPPS` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
