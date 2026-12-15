[**VK_EXT_acquire_drm_display**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_acquire_drm_display.html) — instance extension

## Description

This extension allows an application to take exclusive control of a display using the Direct Rendering Manager (DRM) interface. When acquired, the display will be under full control of the application until the display is either released or the connector is unplugged.

## New Commands

- [vkAcquireDrmDisplayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireDrmDisplayEXT.html)
- [vkGetDrmDisplayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDrmDisplayEXT.html)

## New Enum Constants

- `VK_EXT_ACQUIRE_DRM_DISPLAY_EXTENSION_NAME`
- `VK_EXT_ACQUIRE_DRM_DISPLAY_SPEC_VERSION`
