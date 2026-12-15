[**VK_EXT_acquire_xlib_display**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_xlib_display.html) — instance extension

## Description

This extension allows an application to take exclusive control on a display currently associated with an X11 screen. When control is acquired, the display will be deassociated from the X11 screen until control is released or the specified display connection is closed. Essentially, the X11 screen will behave as if the monitor has been unplugged until control is released.

## New Commands

- [vkAcquireXlibDisplayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireXlibDisplayEXT.html)
- [vkGetRandROutputDisplayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRandROutputDisplayEXT.html)

## New Enum Constants

- `VK_EXT_ACQUIRE_XLIB_DISPLAY_EXTENSION_NAME`
- `VK_EXT_ACQUIRE_XLIB_DISPLAY_SPEC_VERSION`
