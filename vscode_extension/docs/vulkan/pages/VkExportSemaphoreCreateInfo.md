[**VkExportSemaphoreCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html) — Structure specifying handle types that can be exported from a semaphore

To create a semaphore whose payload **can** be exported to external handles, add a [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html) structure to the `pNext` chain of the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) structure. The `VkExportSemaphoreCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkExportSemaphoreCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkExternalSemaphoreHandleTypeFlags handleTypes;
} VkExportSemaphoreCreateInfo;
```

```c
// Provided by VK_KHR_external_semaphore
// Equivalent to VkExportSemaphoreCreateInfo
typedef VkExportSemaphoreCreateInfo VkExportSemaphoreCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleTypes` is a bitmask of [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) specifying one or more semaphore handle types the application **can** export from the resulting semaphore. The application **can** request multiple handle types for the same semaphore.

### Valid Usage

- The bits in `handleTypes` **must** be supported and compatible, as reported by [VkExternalSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreProperties.html)
- If `handleTypes` includes [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT.html)::`externalSemaphoreDrmSyncobj` feature **must** be enabled
- If `handleTypes` includes [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`semaphoreType` field **must** be [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

## See Also

[VK\_KHR\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkExternalSemaphoreHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
