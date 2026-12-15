[**VK_ANDROID_external_format_resolve**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ANDROID_external_format_resolve.html) — device extension

## Description

This extension enables rendering to Android Hardware Buffers with external formats which cannot be directly represented as renderable in Vulkan, including Y′CBCR formats.

## New Structures

- Extending [VkAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferPropertiesANDROID.html):

  - [VkAndroidHardwareBufferFormatResolvePropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatResolvePropertiesANDROID.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExternalFormatResolveFeaturesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalFormatResolveFeaturesANDROID.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceExternalFormatResolvePropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalFormatResolvePropertiesANDROID.html)

## New Enum Constants

- `VK_ANDROID_EXTERNAL_FORMAT_RESOLVE_EXTENSION_NAME`
- `VK_ANDROID_EXTERNAL_FORMAT_RESOLVE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_FORMAT\_RESOLVE\_PROPERTIES\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_FORMAT\_RESOLVE\_FEATURES\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_FORMAT\_RESOLVE\_PROPERTIES\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html):

  - [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
  - [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
