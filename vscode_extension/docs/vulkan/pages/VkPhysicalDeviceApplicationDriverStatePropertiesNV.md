[**VkPhysicalDeviceApplicationDriverStatePropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStatePropertiesNV.html) — Structure containing application driver state compatibility UUID

The `VkPhysicalDeviceApplicationDriverStatePropertiesNV` structure is defined as:

```c
// Provided by VK_NV_application_driver_state
typedef struct VkPhysicalDeviceApplicationDriverStatePropertiesNV {
    VkStructureType sType;
    void* pNext;
    uint8_t driverStateCompatUUID[VK_UUID_SIZE];
} VkPhysicalDeviceApplicationDriverStatePropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `driverStateCompatUUID` is a universally unique identifier identifying the driver state compatibility class. Blobs captured from a physical device with a given `driverStateCompatUUID` are compatible with any physical device reporting the same `driverStateCompatUUID`.

## Description

If the `VkPhysicalDeviceApplicationDriverStatePropertiesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These are properties of application driver state compatibility for a physical device.

## See Also

[VK\_NV\_application\_driver\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
