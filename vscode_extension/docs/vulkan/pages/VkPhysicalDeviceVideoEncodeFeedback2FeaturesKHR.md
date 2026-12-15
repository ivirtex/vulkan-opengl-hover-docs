[**VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR.html) — Structure describing additional video encode feedback features that can be supported by an implementation

The `VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_feedback2
typedef struct VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 videoEncodeFeedback2;
} VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoEncodeFeedback2` specifies that the implementation supports [per picture partition feedback](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-video-encode-per-partition-feedback) and the following additional [video encode feedback flags](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-video-encode-feedback), as reported in [VkVideoEncodeFeedback2CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedback2CapabilitiesKHR.html) and/or [VkVideoEncodeCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilitiesKHR.html)::`supportedEncodeFeedbackFlags`, respectively:

  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_AVERAGE\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_MIN\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_MAX\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_PICTURE\_PARTITION\_COUNT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).

    > Support for `videoEncodeFeedback2` does not indicate that all video encode profiles support per picture partition feedback and the new video encode feedback flags. Support for individual video encode profiles is subject to video-profile-specific capabilities.

## Description

If the `VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_video\_encode\_feedback2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_feedback2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
