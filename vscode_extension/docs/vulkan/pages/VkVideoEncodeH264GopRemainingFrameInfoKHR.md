[**VkVideoEncodeH264GopRemainingFrameInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264GopRemainingFrameInfoKHR.html) — Structure specifying H.264 encode rate control GOP remaining frame counts

The `VkVideoEncodeH264GopRemainingFrameInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_h264
typedef struct VkVideoEncodeH264GopRemainingFrameInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 useGopRemainingFrames;
    uint32_t gopRemainingI;
    uint32_t gopRemainingP;
    uint32_t gopRemainingB;
} VkVideoEncodeH264GopRemainingFrameInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `useGopRemainingFrames` indicates whether the implementation’s rate control algorithm **should** use the values specified in `gopRemainingI`, `gopRemainingP`, and `gopRemainingB`. If `useGopRemainingFrames` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then the values of `gopRemainingI`, `gopRemainingP`, and `gopRemainingB` are ignored.
- `gopRemainingI` specifies the number of [I frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-i-pic) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-gop) prior to executing the video encode operation.
- `gopRemainingP` specifies the number of [P frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-p-pic) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-gop) prior to executing the video encode operation.
- `gopRemainingB` specifies the number of [B frames](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-b-pic) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-gop) prior to executing the video encode operation.

## Description

Setting `useGopRemainingFrames` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and including this structure in the `pNext` chain of [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html) is only mandatory if the [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`requiresGopRemainingFrames` reported for the used [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). However, implementations **may** use these remaining frame counts, when specified, even when it is not required. In particular, when the application does not use a [regular GOP structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-regular-gop), these values **may** provide additional guidance for the implementation’s rate control algorithm.

The [VkVideoEncodeH264CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeH264CapabilitiesKHR.html)::`prefersGopRemainingFrames` capability is also used to indicate that the implementation’s rate control algorithm **may** operate more accurately if the application specifies the remaining frame counts using this structure.

As with other rate control guidance values, if the effective order and number of frames encoded by the application are not in line with the remaining frame counts specified in this structure at any given point, then the behavior of the implementation’s rate control algorithm **may** deviate from the one expected by the application.

## See Also

[VK\_KHR\_video\_encode\_h264](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_h264.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
