[**VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR.html) — Structure describing whether the implementation provides unified image layouts

The `VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR` structure is defined as:

```c
// Provided by VK_KHR_unified_image_layouts
typedef struct VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR {
    VkStructureType sType;
    void* pNext;
    VkBool32 unifiedImageLayouts;
    VkBool32 unifiedImageLayoutsVideo;
} VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `unifiedImageLayouts` specifies whether usage of [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), where valid, incurs no loss in efficiency. Additionally, it indicates whether it **can** be used in place of [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_FEEDBACK\_LOOP\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html).
- `unifiedImageLayoutsVideo` specifies whether [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) can be used in place of any of the following image layouts with no loss in efficiency:

  - [VK\_IMAGE\_LAYOUT\_VIDEO\_DECODE\_DST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_DECODE\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_DECODE\_DPB\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_DST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_DPB\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_VIDEO\_ENCODE\_QUANTIZATION\_MAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)

## Description

If the `VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceUnifiedImageLayoutsFeaturesKHR`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_KHR\_unified\_image\_layouts](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_unified_image_layouts.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
