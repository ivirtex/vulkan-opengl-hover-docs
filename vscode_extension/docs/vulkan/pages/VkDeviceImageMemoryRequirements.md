[**VkDeviceImageMemoryRequirements**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageMemoryRequirements.html) — (None)

The `VkDeviceImageMemoryRequirements` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkDeviceImageMemoryRequirements {
    VkStructureType sType;
    const void* pNext;
    const VkImageCreateInfo* pCreateInfo;
    VkImageAspectFlagBits planeAspect;
} VkDeviceImageMemoryRequirements;
```

```c
// Provided by VK_KHR_maintenance4
// Equivalent to VkDeviceImageMemoryRequirements
typedef VkDeviceImageMemoryRequirements VkDeviceImageMemoryRequirementsKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pCreateInfo` is a pointer to a [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) structure containing parameters affecting creation of the image to query.
- `planeAspect` is a [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) value specifying the aspect corresponding to the image plane to query. This parameter is ignored unless `pCreateInfo->tiling` is [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), or `pCreateInfo->flags` has [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set.

### Valid Usage

- The `pCreateInfo->pNext` chain **must** not contain a [VkImageSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSwapchainCreateInfoKHR.html) structure
- `pCreateInfo->tiling` **must** not be [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html)
- Applications also **must** not call [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html) with a [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) whose `pNext` chain includes a [VkExternalFormatANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatANDROID.html) structure with non-zero `externalFormat`
- Applications also **must** not call [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html) with a [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) whose `pNext` chain includes a [VkExternalFormatQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatQNX.html) structure with non-zero `externalFormat`
- If `pCreateInfo->format` specifies a *multi-planar* format and `pCreateInfo->flags` has [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set then `planeAspect` **must** not be [VK\_IMAGE\_ASPECT\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- If `pCreateInfo->flags` has [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set and if the `pCreateInfo->tiling` is [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) or [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), then `planeAspect` **must** be a single valid [multi-planar aspect mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar-image-aspect) bit
- If `planeAspect` is not 0 and `pCreateInfo->flags` does not have [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) set, then `planeAspect` must be a valid [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) value

## See Also

[VK\_KHR\_maintenance4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance4.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html), [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html), [vkGetDeviceImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSparseMemoryRequirements.html), [vkGetDeviceImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSparseMemoryRequirements.html)
