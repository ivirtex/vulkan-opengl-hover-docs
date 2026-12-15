[**vkAcquireFullScreenExclusiveModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireFullScreenExclusiveModeEXT.html) — Acquire full-screen exclusive mode for a swapchain

To acquire exclusive full-screen access for a swapchain, call:

```c
// Provided by VK_EXT_full_screen_exclusive
VkResult vkAcquireFullScreenExclusiveModeEXT(
    VkDevice device,
    VkSwapchainKHR swapchain);
```

## Parameters

- `device` is the device associated with `swapchain`.
- `swapchain` is the swapchain to acquire exclusive full-screen access for.

### Valid Usage

- `swapchain` **must** not be in the retired state
- `swapchain` **must** be a swapchain created with a [VkSurfaceFullScreenExclusiveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveInfoEXT.html) structure, with `fullScreenExclusive` set to [VK\_FULL\_SCREEN\_EXCLUSIVE\_APPLICATION\_CONTROLLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFullScreenExclusiveEXT.html)
- `swapchain` **must** not currently have exclusive full-screen access

A return value of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) indicates that the `swapchain` successfully acquired exclusive full-screen access. The swapchain will retain this exclusivity until either the application releases exclusive full-screen access with [vkReleaseFullScreenExclusiveModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseFullScreenExclusiveModeEXT.html), destroys the swapchain, or if any of the swapchain commands return [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) indicating that the mode was lost because of platform-specific changes.

If the swapchain was unable to acquire exclusive full-screen access to the display then [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned. An application **can** attempt to acquire exclusive full-screen access again for the same swapchain even if this command fails, or if [VK\_ERROR\_FULL\_SCREEN\_EXCLUSIVE\_MODE\_LOST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) has been returned by a swapchain command.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_full\_screen\_exclusive](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_full_screen_exclusive.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)
