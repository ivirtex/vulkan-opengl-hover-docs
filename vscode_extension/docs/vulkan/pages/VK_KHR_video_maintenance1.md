[**VK_KHR_video_maintenance1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_maintenance1.html) — device extension

## Description

`VK_KHR_video_maintenance1` adds a collection of minor video coding features, none of which would warrant an entire extension of their own.

The new features are as follows:

- Allow creating buffers that can be used in video coding operations, independent of the used video profile, using the new buffer creation flag [VK\_BUFFER\_CREATE\_VIDEO\_PROFILE\_INDEPENDENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html).
- Allow creating images that can be used as decode output or encode input pictures, independent of the used video profile, using the new image creation flag [VK\_IMAGE\_CREATE\_VIDEO\_PROFILE\_INDEPENDENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html).
- Allow specifying queries used by video coding operations as part of the video coding command parameters, instead of using begin/end query when the video session is created using the new video session creation flag [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_QUERIES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html).

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVideoMaintenance1FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoMaintenance1FeaturesKHR.html)
- Extending [VkVideoDecodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeInfoKHR.html), [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html):

  - [VkVideoInlineQueryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoInlineQueryInfoKHR.html)

## New Enum Constants

- `VK_KHR_VIDEO_MAINTENANCE_1_EXTENSION_NAME`
- `VK_KHR_VIDEO_MAINTENANCE_1_SPEC_VERSION`
- Extending [VkBufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html):

  - [VK\_BUFFER\_CREATE\_VIDEO\_PROFILE\_INDEPENDENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_VIDEO\_PROFILE\_INDEPENDENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VIDEO\_MAINTENANCE\_1\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_VIDEO\_INLINE\_QUERY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkVideoSessionCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html):

  - [VK\_VIDEO\_SESSION\_CREATE\_INLINE\_QUERIES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionCreateFlagBitsKHR.html)
