[**VkMemoryDedicatedRequirements**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedRequirements.html) — Structure describing dedicated allocation requirements of buffer and image resources

The `VkMemoryDedicatedRequirements` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkMemoryDedicatedRequirements {
    VkStructureType sType;
    void* pNext;
    VkBool32 prefersDedicatedAllocation;
    VkBool32 requiresDedicatedAllocation;
} VkMemoryDedicatedRequirements;
```

```c
// Provided by VK_KHR_dedicated_allocation
// Equivalent to VkMemoryDedicatedRequirements
typedef VkMemoryDedicatedRequirements VkMemoryDedicatedRequirementsKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `prefersDedicatedAllocation` specifies that the implementation would prefer a dedicated allocation for this resource. The application is still free to suballocate the resource but it **may** get better performance if a dedicated allocation is used.
- `requiresDedicatedAllocation` specifies that a dedicated allocation is required for this resource.

## Description

To determine the dedicated allocation requirements of a buffer or image or tensor resource, add a [VkMemoryDedicatedRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedRequirements.html) structure to the `pNext` chain of the [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html) structure passed as the `pMemoryRequirements` parameter of [vkGetBufferMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements2.html), [vkGetTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorMemoryRequirementsARM.html), [vkGetDeviceBufferMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceBufferMemoryRequirements.html), [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html), or [vkGetImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageMemoryRequirements2.html) respectively.

Constraints on the values returned for buffer resources are:

- `requiresDedicatedAllocation` **may** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the `pNext` chain of [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html) for the call to `vkCreateBuffer` used to create the buffer being queried included a [VkExternalMemoryBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryBufferCreateInfo.html) structure, and any of the handle types specified in [VkExternalMemoryBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryBufferCreateInfo.html)::`handleTypes` requires dedicated allocation, as reported by [vkGetPhysicalDeviceExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalBufferProperties.html) in `VkExternalBufferProperties`::`externalMemoryProperties.externalMemoryFeatures`. Otherwise, `requiresDedicatedAllocation` will be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).
- When the implementation sets `requiresDedicatedAllocation` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), it **must** also set `prefersDedicatedAllocation` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).
- If [VK\_BUFFER\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) was set in [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`flags` when `buffer` was created, then both `prefersDedicatedAllocation` and `requiresDedicatedAllocation` will be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

Constraints on the values returned for image resources are:

- `requiresDedicatedAllocation` **may** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) for the call to [vkCreateImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImage.html) used to create the image being queried included a [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html) structure, and any of the handle types specified in [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html)::`handleTypes` requires dedicated allocation, as reported by [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) in `VkExternalImageFormatProperties`::`externalMemoryProperties.externalMemoryFeatures`.
- `requiresDedicatedAllocation` **may** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the image’s tiling is [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).
- `requiresDedicatedAllocation` will otherwise be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).
- If [VK\_IMAGE\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) was set in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`flags` when `image` was created, then both `prefersDedicatedAllocation` and `requiresDedicatedAllocation` will be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

Constraints on the values returned for tensor resources are:

- `requiresDedicatedAllocation` **may** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the `pNext` chain of [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) for the call to `vkCreateTensorARM` used to create the tensor being queried included a [VkExternalMemoryTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryTensorCreateInfoARM.html) structure, and any of the handle types specified in [VkExternalMemoryTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryTensorCreateInfoARM.html)::`handleTypes` requires dedicated allocation, as reported by [vkGetPhysicalDeviceExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalTensorPropertiesARM.html) in `VkExternalTensorPropertiesARM`::`externalMemoryProperties.externalMemoryFeatures`.
- `requiresDedicatedAllocation` will be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`tiling` provided via the [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) structure for the call to [vkCreateTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorARM.html) used to create the tensor being queried was [VK\_TENSOR\_TILING\_BLOCK\_U\_INTERLEAVED\_64K\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `requiresDedicatedAllocation` will otherwise be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).
- When the implementation sets `requiresDedicatedAllocation` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), it **must** also set `prefersDedicatedAllocation` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

## See Also

[VK\_KHR\_dedicated\_allocation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dedicated_allocation.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
