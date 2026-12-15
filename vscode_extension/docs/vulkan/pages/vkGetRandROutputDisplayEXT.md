[**vkGetRandROutputDisplayEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRandROutputDisplayEXT.html) — Query the VkDisplayKHR corresponding to an X11 RandR Output

When acquiring displays from an X11 server, an application may also wish to enumerate and identify them using a native handle rather than a `VkDisplayKHR` handle. To determine the `VkDisplayKHR` handle corresponding to an X11 RandR Output, call:

```c
// Provided by VK_EXT_acquire_xlib_display
VkResult vkGetRandROutputDisplayEXT(
    VkPhysicalDevice physicalDevice,
    Display* dpy,
    RROutput rrOutput,
    VkDisplayKHR* pDisplay);
```

## Parameters

- `physicalDevice` is the physical device to query the display handle on.
- `dpy` is a connection to the X11 server from which `rrOutput` was queried.
- `rrOutput` is an X11 RandR output ID.
- `pDisplay` is a pointer to a [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) handle where the display is returned.

## Description

If there is no [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) corresponding to `rrOutput` on `physicalDevice`, [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) will be returned in `pDisplay`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_acquire\_xlib\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_xlib_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
