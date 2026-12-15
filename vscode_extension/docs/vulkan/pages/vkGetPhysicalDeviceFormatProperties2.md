[**vkGetPhysicalDeviceFormatProperties2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html) — Lists physical device's format capabilities

To query supported format features which are properties of the physical device, call:

```c
// Provided by VK_VERSION_1_1
void vkGetPhysicalDeviceFormatProperties2(
    VkPhysicalDevice physicalDevice,
    VkFormat format,
    VkFormatProperties2* pFormatProperties);
```

```c
// Provided by VK_KHR_get_physical_device_properties2
// Equivalent to vkGetPhysicalDeviceFormatProperties2
void vkGetPhysicalDeviceFormatProperties2KHR(
    VkPhysicalDevice physicalDevice,
    VkFormat format,
    VkFormatProperties2* pFormatProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the format properties.
- `format` is the format whose properties are queried.
- `pFormatProperties` is a pointer to a [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html) structure in which physical device properties for `format` are returned.

## Description

`vkGetPhysicalDeviceFormatProperties2` behaves similarly to [vkGetPhysicalDeviceFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties.html), with the ability to return extended information in a `pNext` chain of output structures.

### Valid Usage

- If Vulkan 1.3 is not supported, the [`maintenance5`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance5) feature is not supported, and the [`ycbcr2plane444Formats`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-ycbcr2plane444Formats) feature is not supported, `format` **must** not be [VK\_FORMAT\_G8\_B8R8\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), or [VK\_FORMAT\_G16\_B16R16\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## See Also

[VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
