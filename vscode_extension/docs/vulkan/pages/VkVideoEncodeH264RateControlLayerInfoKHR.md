[**VkVideoEncodeH264RateControlLayerInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264RateControlLayerInfoKHR.html) — Structure describing H.264 per-layer rate control parameters

The `VkVideoEncodeH264RateControlLayerInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264RateControlLayerInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 useMinQp;
    VkVideoEncodeH264QpKHR minQp;
    VkBool32 useMaxQp;
    VkVideoEncodeH264QpKHR maxQp;
    VkBool32 useMaxFrameSize;
    VkVideoEncodeH264FrameSizeKHR maxFrameSize;
} VkVideoEncodeH264RateControlLayerInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `useMinQp` indicates whether the QP values determined by rate control will be clamped to the lower bounds on the QP values specified in `minQp`.
- `minQp` specifies the lower bounds on the QP values, for each picture type, that the implementation’s rate control algorithm will use when `useMinQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `useMaxQp` indicates whether the QP values determined by rate control will be clamped to the upper bounds on the QP values specified in `maxQp`.
- `maxQp` specifies the upper bounds on the QP values, for each picture type, that the implementation’s rate control algorithm will use when `useMaxQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- `useMaxFrameSize` indicates whether the implementation’s rate control algorithm **should** use the values specified in `maxFrameSize` as the upper bounds on the encoded frame size for each picture type.
- `maxFrameSize` specifies the upper bounds on the encoded frame size, for each picture type, when `useMaxFrameSize` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

## Description

When used, the values in `minQp` and `maxQp` guarantee that the effective QP values used by the implementation will respect those lower and upper bounds, respectively. However, limiting the range of QP values that the implementation is able to use will also limit the capabilities of the implementation’s rate control algorithm to comply to other constraints. In particular, the implementation **may** not be able to comply to the following:

- The average and/or peak [bitrate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-bitrate) values to be used for the encoded bitstream specified in the `averageBitrate` and `maxBitrate` members of the [VkVideoEncodeRateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlLayerInfoKHR.html) structure.
- The upper bounds on the encoded frame size, for each picture type, specified in the `maxFrameSize` member of `VkVideoEncodeH264RateControlLayerInfoKHR`.

> In general, applications need to configure rate control parameters appropriately in order to be able to get the desired rate control behavior, as described in the [Video Encode Rate Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control) section.

When an instance of this structure is included in the `pNext` chain of a [VkVideoEncodeRateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlLayerInfoKHR.html) structure specified in one of the elements of the `pLayers` array member of the [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html) structure passed to the [vkCmdControlVideoCodingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdControlVideoCodingKHR.html) command, [VkVideoCodingControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlInfoKHR.html)::`flags` includes [VK\_VIDEO\_CODING\_CONTROL\_ENCODE\_RATE\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodingControlFlagBitsKHR.html), and the bound video session was created with the video codec operation [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_H264\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), it specifies the H.264-specific rate control parameters of the rate control layer corresponding to that element of `pLayers`.

### Valid Usage

- If `useMinQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the `qpI`, `qpP`, and `qpB` members of `minQp` **must** all be between [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`minQp` and [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`maxQp`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile
- If `useMaxQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the `qpI`, `qpP`, and `qpB` members of `maxQp` **must** all be between [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`minQp` and [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`maxQp`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile
- If `useMinQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`flags`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile, does not include [VK\_VIDEO\_ENCODE\_H264\_CAPABILITY\_PER\_PICTURE\_TYPE\_MIN\_MAX\_QP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilityFlagBitsKHR.html), then the `qpI`, `qpP`, and `qpB` members of `minQp` **must** all specify the same value
- If `useMaxQp` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`flags`, as returned by [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) for the used video profile, does not include [VK\_VIDEO\_ENCODE\_H264\_CAPABILITY\_PER\_PICTURE\_TYPE\_MIN\_MAX\_QP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilityFlagBitsKHR.html), then the `qpI`, `qpP`, and `qpB` members of `maxQp` **must** all specify the same value
- If `useMinQp` and `useMaxQp` are both [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the `qpI`, `qpP`, and `qpB` members of `minQp` **must** all be less than or equal to the respective members of `maxQp`

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeH264FrameSizeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264FrameSizeKHR.html), [VkVideoEncodeH264QpKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264QpKHR.html)
