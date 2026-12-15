[**VkImageViewSampleWeightCreateInfoQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewSampleWeightCreateInfoQCOM.html) — Structure describing weight sampling parameters for image view

If the `pNext` chain includes a `VkImageViewSampleWeightCreateInfoQCOM` structure, then that structure includes a parameter specifying the parameters for weight image views used in [weight image sampling](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage).

The `VkImageViewSampleWeightCreateInfoQCOM` structure is defined as:

```c
// Provided by VK_QCOM_image_processing
typedef struct VkImageViewSampleWeightCreateInfoQCOM {
    VkStructureType sType;
    const void* pNext;
    VkOffset2D filterCenter;
    VkExtent2D filterSize;
    uint32_t numPhases;
} VkImageViewSampleWeightCreateInfoQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `filterCenter` is a [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html) describing the location of the weight filter origin.
- `filterSize` is a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) specifying weight filter dimensions.
- `numPhases` is the number of sub-pixel filter phases.

## Description

The `filterCenter` specifies the origin or center of the filter kernel, as described in [Weight Sampling Operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage-filteroperation). The `numPhases` describes the number of sub-pixel filter phases as described in [Weight Sampling Phases](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage-filterphases).

### Valid Usage

- `filterSize.width` **must** be less than or equal to [`VkPhysicalDeviceImageProcessingPropertiesQCOM`::`maxWeightFilterDimension.width`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-weightfilter-maxdimension)
- `filterSize.height` **must** be less than or equal to [`VkPhysicalDeviceImageProcessingPropertiesQCOM`::`maxWeightFilterDimension.height`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-weightfilter-maxdimension)
- `filterCenter.x` **must** be less than or equal to (filterSize.width - 1)
- `filterCenter.y` **must** be less than or equal to (filterSize.height - 1)
- `numPhases` **must** be a power of two squared value (i.e., 1, 4, 16, 64, 256, etc.)
- `numPhases` **must** be less than or equal to [`VkPhysicalDeviceImageProcessingPropertiesQCOM`::`maxWeightFilterPhases`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-weightfilter-phases)

## See Also

[VK\_QCOM\_image\_processing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_image_processing.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
