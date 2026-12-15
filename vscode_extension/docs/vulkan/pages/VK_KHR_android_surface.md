[**VK_KHR_android_surface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_android_surface.html) — instance extension

## Description

The `VK_KHR_android_surface` extension is an instance extension. It provides a mechanism to create a [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) object (defined by the `VK_KHR_surface` extension) that refers to an [ANativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/ANativeWindow.html), Android’s native surface type. The [ANativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/ANativeWindow.html) represents the producer endpoint of any buffer queue, regardless of consumer endpoint. Common consumer endpoints for `ANativeWindows` are the system window compositor, video encoders, and application-specific compositors importing the images through a `SurfaceTexture`.

## New Base Types

- [ANativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/ANativeWindow.html)

## New Commands

- [vkCreateAndroidSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAndroidSurfaceKHR.html)

## New Structures

- [VkAndroidSurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidSurfaceCreateInfoKHR.html)

## New Bitmasks

- [VkAndroidSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidSurfaceCreateFlagsKHR.html)

## New Enum Constants

- `VK_KHR_ANDROID_SURFACE_EXTENSION_NAME`
- `VK_KHR_ANDROID_SURFACE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ANDROID\_SURFACE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
