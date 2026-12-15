[**VK_OHOS_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_surface.html) — instance extension

## Description

The `VK_OHOS_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to an [OHNativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/OHNativeWindow.html), the native surface type of Open Harmony OS. Common consumer endpoints for `OHNativeWindows` are the system window compositor, video encoders, and application-specific compositors.

## New Base Types

- [OHNativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/OHNativeWindow.html)

## New Commands

- [vkCreateSurfaceOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSurfaceOHOS.html)

## New Structures

- [VkSurfaceCreateInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateInfoOHOS.html)

## New Bitmasks

- [VkSurfaceCreateFlagsOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateFlagsOHOS.html)

## New Enum Constants

- `VK_OHOS_SURFACE_EXTENSION_NAME`
- `VK_OHOS_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CREATE\_INFO\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
