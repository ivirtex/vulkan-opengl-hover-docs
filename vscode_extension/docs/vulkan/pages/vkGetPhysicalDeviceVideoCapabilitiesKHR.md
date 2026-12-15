[**vkGetPhysicalDeviceVideoCapabilitiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) — Query video coding capabilities

To query video coding capabilities for a specific video profile, call:

```c
// Provided by VK_KHR_video_queue
VkResult vkGetPhysicalDeviceVideoCapabilitiesKHR(
    VkPhysicalDevice physicalDevice,
    const VkVideoProfileInfoKHR* pVideoProfile,
    VkVideoCapabilitiesKHR* pCapabilities);
```

## Parameters

- `physicalDevice` is the physical device from which to query the video decode or encode capabilities.
- `pVideoProfile` is a pointer to a [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html) structure.
- `pCapabilities` is a pointer to a [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html) structure in which the capabilities are returned.

## Description

If the [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) described by `pVideoProfile` is supported by the implementation, then this command returns [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) and `pCapabilities` is filled with the capabilities supported with the specified video profile. Otherwise, one of the [video-profile-specific error codes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profile-error-codes) is returned.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html#_description)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`, `VK_ERROR_VIDEO_PICTURE_LAYOUT_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_CODEC_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_FORMAT_NOT_SUPPORTED_KHR`, `VK_ERROR_VIDEO_PROFILE_OPERATION_NOT_SUPPORTED_KHR`

## See Also

[VK\_KHR\_video\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_queue.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html), [VkVideoProfileInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoProfileInfoKHR.html)
