[**VkDisplaySurfaceStereoCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoCreateInfoNV.html) — Structure specifying stereo parameters of a newly created display plane surface object

The `VkDisplaySurfaceStereoCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_display_stereo
typedef struct VkDisplaySurfaceStereoCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkDisplaySurfaceStereoTypeNV stereoType;
} VkDisplaySurfaceStereoCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stereoType` is a [VkDisplaySurfaceStereoTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html) value specifying the type of 3D stereo presentation the display will be configured for.

## See Also

[VK\_NV\_display\_stereo](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_display_stereo.html), [VkDisplaySurfaceStereoTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
