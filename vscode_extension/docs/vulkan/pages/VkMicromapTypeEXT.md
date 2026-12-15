[**VkMicromapTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html) — Type of micromap

Values which **can** be set in [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html)::`type` specifying the type of micromap, are:

```c
// Provided by VK_EXT_opacity_micromap
typedef enum VkMicromapTypeEXT {
    VK_MICROMAP_TYPE_OPACITY_MICROMAP_EXT = 0,
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_NV_displacement_micromap
    VK_MICROMAP_TYPE_DISPLACEMENT_MICROMAP_NV = 1000397000,
#endif
} VkMicromapTypeEXT;
```

## Description

- [VK\_MICROMAP\_TYPE\_OPACITY\_MICROMAP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html) is a micromap containing data to control the opacity of a triangle.
- [VK\_MICROMAP\_TYPE\_DISPLACEMENT\_MICROMAP\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTypeEXT.html) is a micromap containing data to control the displacement of subtriangles within a triangle.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkMicromapBuildInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapBuildInfoEXT.html), [VkMicromapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapCreateInfoEXT.html)
