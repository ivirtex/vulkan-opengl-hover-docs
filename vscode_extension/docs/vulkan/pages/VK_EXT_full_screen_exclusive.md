[**VK_EXT_full_screen_exclusive**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_full_screen_exclusive.html) — device extension

## Description

This extension allows applications to set the policy for swapchain creation and presentation mechanisms relating to full-screen access. Implementations may be able to acquire exclusive access to a particular display for an application window that covers the whole screen. This can increase performance on some systems by bypassing composition, however it can also result in disruptive or expensive transitions in the underlying windowing system when a change occurs.

Applications can choose between explicitly disallowing or allowing this behavior, letting the implementation decide, or managing this mode of operation directly using the new [vkAcquireFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireFullScreenExclusiveModeEXT.html) and [vkReleaseFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseFullScreenExclusiveModeEXT.html) commands.

## New Commands

- [vkAcquireFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireFullScreenExclusiveModeEXT.html)
- [vkGetPhysicalDeviceSurfacePresentModes2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSurfacePresentModes2EXT.html)
- [vkReleaseFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseFullScreenExclusiveModeEXT.html)

If [VK\_KHR\_device\_group](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html) or [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [vkGetDeviceGroupSurfacePresentModes2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupSurfacePresentModes2EXT.html)

## New Structures

- Extending [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkSurfaceFullScreenExclusiveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveInfoEXT.html)
- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSurfaceCapabilitiesFullScreenExclusiveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesFullScreenExclusiveEXT.html)

If [VK\_KHR\_win32\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_win32_surface.html) is supported:

- Extending [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkSurfaceFullScreenExclusiveWin32InfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveWin32InfoEXT.html)

## New Enums

- [VkFullScreenExclusiveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html)

## New Enum Constants

- `VK_EXT_FULL_SCREEN_EXCLUSIVE_EXTENSION_NAME`
- `VK_EXT_FULL_SCREEN_EXCLUSIVE_SPEC_VERSION`
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES\_FULL\_SCREEN\_EXCLUSIVE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_FULL\_SCREEN\_EXCLUSIVE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_win32\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_win32_surface.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SURFACE\_FULL\_SCREEN\_EXCLUSIVE\_WIN32\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
