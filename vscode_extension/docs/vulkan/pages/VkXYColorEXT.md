[**VkXYColorEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkXYColorEXT.html) — Specify X,Y chromaticity coordinates

The `VkXYColorEXT` structure is defined as:

```c
// Provided by VK_EXT_hdr_metadata
typedef struct VkXYColorEXT {
    float x;
    float y;
} VkXYColorEXT;
```

## Members

- `x` is the x chromaticity coordinate.
- `y` is the y chromaticity coordinate.

## Description

Chromaticity coordinates are as specified in CIE 15:2004 “Calculation of chromaticity coordinates” (Section 7.3) and are limited to between 0 and 1 for real colors.

## See Also

[VK\_EXT\_hdr\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_hdr_metadata.html), [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html)
