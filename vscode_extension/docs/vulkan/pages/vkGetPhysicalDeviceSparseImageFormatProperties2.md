[**vkGetPhysicalDeviceSparseImageFormatProperties2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties2.html) — Retrieve properties of an image format applied to sparse images

`vkGetPhysicalDeviceSparseImageFormatProperties2` returns an array of [VkSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html). Each element describes properties for one set of image aspects that are bound simultaneously for a `VkImage` created with the provided image creation parameters. This is usually one element for each aspect in the image, but for interleaved depth/stencil images there is only one element describing the combined aspects.

```c
// Provided by VK_VERSION_1_1
void vkGetPhysicalDeviceSparseImageFormatProperties2(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceSparseImageFormatInfo2* pFormatInfo,
    uint32_t* pPropertyCount,
    VkSparseImageFormatProperties2* pProperties);
```

```c
// Provided by VK_KHR_get_physical_device_properties2
// Equivalent to vkGetPhysicalDeviceSparseImageFormatProperties2
void vkGetPhysicalDeviceSparseImageFormatProperties2KHR(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceSparseImageFormatInfo2* pFormatInfo,
    uint32_t* pPropertyCount,
    VkSparseImageFormatProperties2* pProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the sparse image format properties.
- `pFormatInfo` is a pointer to a [VkPhysicalDeviceSparseImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSparseImageFormatInfo2.html) structure containing input parameters to the command.
- `pPropertyCount` is a pointer to an integer related to the number of sparse format properties available or queried, as described below.
- `pProperties` is either `NULL` or a pointer to an array of [VkSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html) structures.

## Description

`vkGetPhysicalDeviceSparseImageFormatProperties2` behaves identically to [vkGetPhysicalDeviceSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties.html), with the ability to return extended information by adding extending structures to the `pNext` chain of its `pProperties` parameter.

## See Also

[VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceSparseImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSparseImageFormatInfo2.html), [VkSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html)
