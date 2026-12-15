[**VkPhysicalDeviceVideoMaintenance2FeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoMaintenance2FeaturesKHR.html) — Structure describing the video maintenance features that can be supported by an implementation

The `VkPhysicalDeviceVideoMaintenance2FeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_maintenance2
typedef struct VkPhysicalDeviceVideoMaintenance2FeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 videoMaintenance2;
} VkPhysicalDeviceVideoMaintenance2FeaturesKHR;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoMaintenance2` specifies that the implementation supports the following:

  - Support for issuing [video coding control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding-control) commands against video decode sessions without a bound video session parameters object.
  - The new video session creation flag [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_SESSION\_PARAMETERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html) for video decode sessions.
  - Required support for the [rate control mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-modes) [VK\_VIDEO\_ENCODE\_RATE\_CONTROL\_MODE\_DISABLED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagBitsKHR.html) for the following video encode profiles:

    - [H.264 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-profile);
    - [H.265 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile);
    - [AV1 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile).
  - Additional guarantees on Video Std parameters used with video encode profiles that the implementations support without the need to [override](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides) them.

## Description

If the `VkPhysicalDeviceVideoMaintenance2FeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVideoMaintenance2FeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_video\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_maintenance2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
