[**VkSampleLocationsInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationsInfoEXT.html) — Structure specifying a set of sample locations

The `VkSampleLocationsInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_sample_locations
typedef struct VkSampleLocationsInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkSampleCountFlagBits sampleLocationsPerPixel;
    VkExtent2D sampleLocationGridSize;
    uint32_t sampleLocationsCount;
    const VkSampleLocationEXT* pSampleLocations;
} VkSampleLocationsInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `sampleLocationsPerPixel` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value specifying the number of sample locations per pixel.
- `sampleLocationGridSize` is the size of the sample location grid to select custom sample locations for.
- `sampleLocationsCount` is the number of sample locations in `pSampleLocations`.
- `pSampleLocations` is a pointer to an array of `sampleLocationsCount` [VkSampleLocationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationEXT.html) structures.

## Description

This structure **can** be used either to specify the sample locations to be used for rendering or to specify the set of sample locations an image subresource has been last rendered with for the purposes of layout transitions of depth/stencil images created with [VK\_IMAGE\_CREATE\_SAMPLE\_LOCATIONS\_COMPATIBLE\_DEPTH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html).

The sample locations in `pSampleLocations` specify `sampleLocationsPerPixel` number of sample locations for each pixel in the grid of the size specified in `sampleLocationGridSize`. The sample location for sample i at the pixel grid location (x,y) is taken from `pSampleLocations`\[(x + y × `sampleLocationGridSize.width`) × `sampleLocationsPerPixel` + i].

If the render pass has a fragment density map, the implementation will choose the sample locations for the fragment and the contents of `pSampleLocations` **may** be ignored.

### Valid Usage

- `sampleLocationsPerPixel` **must** be a valid [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value that is set in [VkPhysicalDeviceSampleLocationsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSampleLocationsPropertiesEXT.html)::`sampleLocationSampleCounts`
- `sampleLocationsCount` **must** equal `sampleLocationsPerPixel` × `sampleLocationGridSize.width` × `sampleLocationGridSize.height`

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkAttachmentSampleLocationsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentSampleLocationsEXT.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkPipelineSampleLocationsStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineSampleLocationsStateCreateInfoEXT.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkSampleLocationEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubpassSampleLocationsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassSampleLocationsEXT.html), [vkCmdSetSampleLocationsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleLocationsEXT.html)
