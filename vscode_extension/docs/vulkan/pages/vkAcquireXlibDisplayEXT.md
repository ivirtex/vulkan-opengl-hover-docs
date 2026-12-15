[**vkAcquireXlibDisplayEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireXlibDisplayEXT.html) — Acquire access to a VkDisplayKHR using Xlib

To acquire permission to directly access a display in Vulkan from an X11 server, call:

```c
// Provided by VK_EXT_acquire_xlib_display
VkResult vkAcquireXlibDisplayEXT(
    VkPhysicalDevice physicalDevice,
    Display* dpy,
    VkDisplayKHR display);
```

## Parameters

- `physicalDevice` is the physical device the display is on.
- `dpy` is a connection to the X11 server that currently owns `display`.
- `display` is the display the caller wishes to control in Vulkan.

## Description

All permissions necessary to control the display are granted to the Vulkan instance associated with `physicalDevice` until the display is released or the X11 connection specified by `dpy` is terminated. Permission to access the display **may** be temporarily revoked during periods when the X11 server from which control was acquired itself loses access to `display`. During such periods, operations which require access to the display **must** fail with an appropriate error code. If the X11 server associated with `dpy` does not own `display`, or if permission to access it has already been acquired by another entity, the call **must** return the error code [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> One example of when an X11 server loses access to a display is when it loses ownership of its virtual terminal.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_acquire\_xlib\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_xlib_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
