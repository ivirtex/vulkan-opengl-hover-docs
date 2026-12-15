[**vkAcquireWinrtDisplayNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireWinrtDisplayNV.html) — Acquire access to a VkDisplayKHR

To acquire permission to directly access a display in Vulkan on Windows 10, call:

```c
// Provided by VK_NV_acquire_winrt_display
VkResult vkAcquireWinrtDisplayNV(
    VkPhysicalDevice physicalDevice,
    VkDisplayKHR display);
```

## Parameters

- `physicalDevice` is the physical device the display is on.
- `display` is the display the caller wishes to control in Vulkan.

## Description

All permissions necessary to control the display are granted to the Vulkan instance associated with `physicalDevice` until the display is released or the application is terminated. Permission to access the display **may** be revoked by events that cause Windows 10 itself to lose access to `display`. If this has happened, operations which require access to the display **must** fail with an appropriate error code. If permission to access `display` has already been acquired by another entity, the call **must** return the error code [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> The Vulkan instance acquires control of a [“winrt::Windows::Devices::Display::Core::DisplayTarget”](https://docs.microsoft.com/en-us/uwp/api/windows.devices.display.core.displaytarget) by performing an operation equivalent to [“winrt::Windows::Devices::Display::Core::DisplayManager.TryAcquireTarget()”](https://docs.microsoft.com/en-us/uwp/api/windows.devices.display.core.displaymanager.tryacquiretarget) on the “DisplayTarget”.

> One example of when Windows 10 loses access to a display is when the display is hot-unplugged.

> One example of when a display has already been acquired by another entity is when the Windows desktop compositor (DWM) is in control of the display. Beginning with Windows 10 version 2004 it is possible to cause DWM to release a display by using the “Advanced display settings” sub-page of the “Display settings” control panel. [vkAcquireWinrtDisplayNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireWinrtDisplayNV.html) does not itself cause DWM to release a display; this action must be performed outside of Vulkan.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_acquire\_winrt\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_acquire_winrt_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
