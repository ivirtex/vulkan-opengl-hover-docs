[**VK_KHR_video_encode_feedback2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_feedback2.html) — device extension

## Description

This extension builds upon the `VK_QUERY_TYPE_VIDEO_ENCODE_FEEDBACK_KHR` queries introduced by the `VK_KHR_video_encode_queue` extension and extends the set of supported video encode feedback values with additional statistics about the encoded picture, including per picture partition feedback values.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeFeedback2FeaturesKHR.html)
- Extending [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html):

  - [VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR.html)
- Extending [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html):

  - [VkVideoEncodeFeedback2CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedback2CapabilitiesKHR.html)

## New Enums

- [VkVideoEncodePerPartitionFeedbackFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagBitsKHR.html)

## New Bitmasks

- [VkVideoEncodePerPartitionFeedbackFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodePerPartitionFeedbackFlagsKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_ENCODE_FEEDBACK_2_EXTENSION_NAME`
- `VK_KHR_VIDEO_ENCODE_FEEDBACK_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VIDEO\_ENCODE\_FEEDBACK\_2\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUERY\_POOL\_VIDEO\_ENCODE\_PER\_PARTITION\_FEEDBACK\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_ENCODE\_FEEDBACK\_2\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoEncodeFeedbackFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html):

  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_AVERAGE\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_MAX\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_MIN\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_PICTURE\_PARTITION\_COUNT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
  - [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html)
