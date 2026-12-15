[**VkPhysicalDeviceImageTilingControlFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageTilingControlFeaturesEXT.html) — Structure describing features supported by VK_EXT_image_tiling_control

The `VkPhysicalDeviceImageTilingControlFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_image_tiling_control
typedef struct VkPhysicalDeviceImageTilingControlFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 imageTilingControl;
} VkPhysicalDeviceImageTilingControlFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageTilingControl` indicates that the implementation supports control of optimal tiling arrangements at image creation time.

## Description

If the `VkPhysicalDeviceImageTilingControlFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceImageTilingControlFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_image\_tiling\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_tiling_control.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
