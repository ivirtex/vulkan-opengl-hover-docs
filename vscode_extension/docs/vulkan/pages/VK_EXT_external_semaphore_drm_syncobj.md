[**VK_EXT_external_semaphore_drm_syncobj**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_semaphore_drm_syncobj.html) — device extension

## Description

This extension adds the ability to import and export timeline semaphores as DRM synchronization objects (syncobj).

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_EXTERNAL_SEMAPHORE_DRM_SYNCOBJ_EXTENSION_NAME`
- `VK_EXT_EXTERNAL_SEMAPHORE_DRM_SYNCOBJ_SPEC_VERSION`
- Extending [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html):

  - [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_SEMAPHORE\_DRM\_SYNCOBJ\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
