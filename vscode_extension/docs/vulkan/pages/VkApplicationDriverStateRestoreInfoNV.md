[**VkApplicationDriverStateRestoreInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationDriverStateRestoreInfoNV.html) — Structure specifying application driver state data to restore

The `VkApplicationDriverStateRestoreInfoNV` structure is defined as:

```c
// Provided by VK_NV_application_driver_state
typedef struct VkApplicationDriverStateRestoreInfoNV {
    VkStructureType sType;
    const void* pNext;
    size_t restoreDataSize;
    const void* pRestoreData;
} VkApplicationDriverStateRestoreInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `restoreDataSize` is the size in bytes of the data pointed to by `pRestoreData`.
- `pRestoreData` is a pointer to the opaque application driver state data to restore, or `NULL` if `restoreDataSize` is zero.

## Description

> Even if the `driverStateCompatUUID` reported by [VkPhysicalDeviceApplicationDriverStatePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStatePropertiesNV.html) via [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html) matches the UUID stored alongside the captured data, the data **may** still be rejected at runtime due to corruption, integrity check failure, or other implementation-defined reasons. In such cases, [vkRestoreApplicationDriverStateNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkRestoreApplicationDriverStateNV.html) returns [VK\_ERROR\_INCOMPATIBLE\_APPLICATION\_DRIVER\_STATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

## See Also

[VK\_NV\_application\_driver\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkRestoreApplicationDriverStateNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkRestoreApplicationDriverStateNV.html)
