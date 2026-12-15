[**VkSampleLocationEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationEXT.html) — Structure specifying the coordinates of a sample location

The `VkSampleLocationEXT` structure is defined as:

```c
// Provided by VK_EXT_sample_locations
typedef struct VkSampleLocationEXT {
    float x;
    float y;
} VkSampleLocationEXT;
```

## Members

- `x` is the horizontal coordinate of the sample’s location.
- `y` is the vertical coordinate of the sample’s location.

## Description

The domain space of the sample location coordinates has an upper-left origin within the pixel in framebuffer space.

The values specified in a `VkSampleLocationEXT` structure are always clamped to the implementation-dependent sample location coordinate range \[`sampleLocationCoordinateRange`\[0],`sampleLocationCoordinateRange`\[1]] that **can** be queried using [VkPhysicalDeviceSampleLocationsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSampleLocationsPropertiesEXT.html).

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkSampleLocationsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationsInfoEXT.html)
