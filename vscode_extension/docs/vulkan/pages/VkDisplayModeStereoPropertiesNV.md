[**VkDisplayModeStereoPropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeStereoPropertiesNV.html) — Structure describing the stereo properties of a display mode

The `VkDisplayModeStereoPropertiesNV` structure is defined as:

```c
// Provided by VK_NV_display_stereo
typedef struct VkDisplayModeStereoPropertiesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 hdmi3DSupported;
} VkDisplayModeStereoPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hdmi3DSupported` indicates whether this display mode can be used for a display surface configured for [VK\_DISPLAY\_SURFACE\_STEREO\_TYPE\_HDMI\_3D\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html).

## See Also

[VK\_NV\_display\_stereo](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_display_stereo.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
