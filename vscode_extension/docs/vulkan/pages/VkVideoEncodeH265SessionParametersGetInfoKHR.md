[**VkVideoEncodeH265SessionParametersGetInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH265SessionParametersGetInfoKHR.html) — Structure specifying parameters for retrieving encoded H.265 parameter set data

The `VkVideoEncodeH265SessionParametersGetInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h265
typedef struct VkVideoEncodeH265SessionParametersGetInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 writeStdVPS;
    VkBool32 writeStdSPS;
    VkBool32 writeStdPPS;
    uint32_t stdVPSId;
    uint32_t stdSPSId;
    uint32_t stdPPSId;
} VkVideoEncodeH265SessionParametersGetInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `writeStdVPS` indicates whether the encoded [H.265 video parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-vps) identified by `stdVPSId` is requested to be retrieved.
- `writeStdSPS` indicates whether the encoded [H.265 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-sps) identified by the pair constructed from `stdVPSId` and `stdSPSId` is requested to be retrieved.
- `writeStdPPS` indicates whether the encoded [H.265 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-pps) identified by the triplet constructed from `stdVPSId`, `stdSPSId`, and `stdPPSId` is requested to be retrieved.
- `stdVPSId` specifies the H.265 video parameter set ID used to identify the retrieved H.265 video, sequence, and/or picture parameter set(s).
- `stdSPSId` specifies the H.265 sequence parameter set ID used to identify the retrieved H.265 sequence and/or picture parameter set(s) when `writeStdSPS` and/or `writeStdPPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `stdPPSId` specifies the H.265 picture parameter set ID used to identify the retrieved H.265 picture parameter set when `writeStdPPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

## Description

When this structure is specified in the `pNext` chain of the [VkVideoEncodeSessionParametersGetInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeSessionParametersGetInfoKHR.html) structure passed to [vkGetEncodedVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetEncodedVideoSessionParametersKHR.html), the command will write encoded parameter data to the output buffer in the following order:

1. The [H.265 video parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-vps) identified by `stdVPSId`, if `writeStdVPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
2. The [H.265 sequence parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-sps) identified by the pair constructed from `stdVPSId` and `stdSPSId`, if `writeStdSPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
3. The [H.265 picture parameter set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-pps) identified by the triplet constructed from `stdVPSId`, `stdSPSId`, and `stdPPSId`, if `writeStdPPS` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

### Valid Usage

- At least one of `writeStdVPS`, `writeStdSPS`, and `writeStdPPS` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)

## See Also

[VK\_KHR\_video\_encode\_h265](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h265.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
