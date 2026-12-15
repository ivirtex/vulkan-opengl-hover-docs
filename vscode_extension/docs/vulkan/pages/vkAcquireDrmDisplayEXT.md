[**vkAcquireDrmDisplayEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireDrmDisplayEXT.html) — Acquire access to a VkDisplayKHR using DRM

To acquire permission to directly control a display in Vulkan from the Direct Rendering Manager (DRM) interface, call:

```c
// Provided by VK_EXT_acquire_drm_display
VkResult vkAcquireDrmDisplayEXT(
    VkPhysicalDevice physicalDevice,
    int32_t drmFd,
    VkDisplayKHR display);
```

## Parameters

- `physicalDevice` is the physical device the display is on.
- `drmFd` is the DRM primary file descriptor.
- `display` is the display the caller wishes Vulkan to control.

## Description

All permissions necessary to control the display are granted to the Vulkan instance associated with the provided `physicalDevice` until the display is either released or the connector is unplugged. The provided `drmFd` **must** correspond to the one owned by the `physicalDevice`. If not, the error code [VK\_ERROR\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) **must** be returned. The DRM FD must have DRM mast⁠er permissions. If any error is encountered during the acquisition of the display, the call **must** return the error code [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

The provided DRM fd should not be closed before the display is released, attempting to do it may result in undefined behavior.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_acquire\_drm\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_drm_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
