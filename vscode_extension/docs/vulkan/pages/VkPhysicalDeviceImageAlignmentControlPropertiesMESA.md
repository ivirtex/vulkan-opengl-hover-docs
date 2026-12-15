[**VkPhysicalDeviceImageAlignmentControlPropertiesMESA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageAlignmentControlPropertiesMESA.html) — Structure describing supported image alignments for a physical device

The `VkPhysicalDeviceImageAlignmentControlPropertiesMESA` structure is defined as:

```c
// Provided by VK_MESA_image_alignment_control
typedef struct VkPhysicalDeviceImageAlignmentControlPropertiesMESA {
    VkStructureType sType;
    void* pNext;
    uint32_t supportedImageAlignmentMask;
} VkPhysicalDeviceImageAlignmentControlPropertiesMESA;
```

## Members

The members of the `VkPhysicalDeviceImageAlignmentControlPropertiesMESA` structure describe the following:

## Description

- `supportedImageAlignmentMask` is a bitwise-or of all potentially supported image alignments for a given physical device when using [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html). If a given alignment is supported, the application **can** request an image to have that alignment. A given set of image creation parameters **may** support a subset of these alignments. To determine if a particular alignment is supported for a given set of image creation parameters, check [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)::`alignment` after chaining in [VkImageAlignmentControlCreateInfoMESA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAlignmentControlCreateInfoMESA.html).

If the `VkPhysicalDeviceImageAlignmentControlPropertiesMESA` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_MESA\_image\_alignment\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MESA_image_alignment_control.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
