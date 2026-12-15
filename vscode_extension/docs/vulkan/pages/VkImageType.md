[**VkImageType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) — Specifies the type of an image object

Possible values of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`imageType`, specifying the basic dimensionality of an image, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkImageType {
    VK_IMAGE_TYPE_1D = 0,
    VK_IMAGE_TYPE_2D = 1,
    VK_IMAGE_TYPE_3D = 2,
} VkImageType;
```

## Description

- [VK\_IMAGE\_TYPE\_1D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) specifies a one-dimensional image.
- [VK\_IMAGE\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) specifies a two-dimensional image.
- [VK\_IMAGE\_TYPE\_3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) specifies a three-dimensional image.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html), [VkPhysicalDeviceSparseImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSparseImageFormatInfo2.html), [VkVideoFormatPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoFormatPropertiesKHR.html), [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html), [vkGetPhysicalDeviceImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties.html), [vkGetPhysicalDeviceSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties.html)
