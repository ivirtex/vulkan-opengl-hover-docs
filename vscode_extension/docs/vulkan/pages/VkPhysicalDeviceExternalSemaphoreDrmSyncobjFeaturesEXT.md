[**VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT.html) — Structure describing the external semaphore DRM syncobj features supported by the implementation

The `VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_external_semaphore_drm_syncobj
typedef struct VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 externalSemaphoreDrmSyncobj;
} VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `externalSemaphoreDrmSyncobj` indicates whether the implementation has support for the [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) external semaphore handle type.

## Description

If the `VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_external\_semaphore\_drm\_syncobj](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_semaphore_drm_syncobj.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
