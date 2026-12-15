[**VkPhysicalDeviceImageProcessingPropertiesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageProcessingPropertiesQCOM.html) — Structure containing image processing properties

The `VkPhysicalDeviceImageProcessingPropertiesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_image_processing
typedef struct VkPhysicalDeviceImageProcessingPropertiesQCOM {
    VkStructureType sType;
    void* pNext;
    uint32_t maxWeightFilterPhases;
    VkExtent2D maxWeightFilterDimension;
    VkExtent2D maxBlockMatchRegion;
    VkExtent2D maxBoxFilterBlockSize;
} VkPhysicalDeviceImageProcessingPropertiesQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxWeightFilterPhases` is the maximum value that **can** be specified for [VkImageViewSampleWeightCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSampleWeightCreateInfoQCOM.html)::`numPhases` in [weight image sampling](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage-filterphases) operations.
- `maxWeightFilterDimension` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) describing the largest dimensions (`width` and `height`) that **can** be specified for [VkImageViewSampleWeightCreateInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSampleWeightCreateInfoQCOM.html)::`filterSize`.
- `maxBlockMatchRegion` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) describing the largest dimensions (`width` and `height`) that **can** be specified for `blockSize` in [block matching](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-blockmatch) operations.
- `maxBoxFilterBlockSize` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) describing the maximum dimensions (`width` and `height`) that **can** be specified for `blocksize` in [box filter sampling](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-boxfilter) operations.

## Description

If the `VkPhysicalDeviceImageProcessingPropertiesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These are properties of the image processing information of a physical device.

## See Also

[VK\_QCOM\_image\_processing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
