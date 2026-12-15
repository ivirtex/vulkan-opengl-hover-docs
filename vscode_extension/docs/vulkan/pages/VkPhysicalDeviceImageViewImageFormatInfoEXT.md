[**VkPhysicalDeviceImageViewImageFormatInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageViewImageFormatInfoEXT.html) — Structure for providing image view type

The `VkPhysicalDeviceImageViewImageFormatInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_filter_cubic
typedef struct VkPhysicalDeviceImageViewImageFormatInfoEXT {
    VkStructureType sType;
    void* pNext;
    VkImageViewType imageViewType;
} VkPhysicalDeviceImageViewImageFormatInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageViewType` is a [VkImageViewType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) value specifying the type of the image view.

## See Also

[VK\_EXT\_filter\_cubic](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_filter_cubic.html), [VkImageViewType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
