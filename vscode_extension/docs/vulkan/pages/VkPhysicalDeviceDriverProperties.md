[**VkPhysicalDeviceDriverProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDriverProperties.html) — Structure containing driver identification information

The `VkPhysicalDeviceDriverProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDeviceDriverProperties {
    VkStructureType sType;
    void* pNext;
    VkDriverId driverID;
    char driverName[VK_MAX_DRIVER_NAME_SIZE];
    char driverInfo[VK_MAX_DRIVER_INFO_SIZE];
    VkConformanceVersion conformanceVersion;
} VkPhysicalDeviceDriverProperties;
```

```c
// Provided by VK_KHR_driver_properties
// Equivalent to VkPhysicalDeviceDriverProperties
typedef VkPhysicalDeviceDriverProperties VkPhysicalDeviceDriverPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `driverID` is a unique identifier for the driver of the physical device.
- `driverName` is an array of [VK\_MAX\_DRIVER\_NAME\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_NAME_SIZE.html) `char` containing a null-terminated UTF-8 string which is the name of the driver.
- `driverInfo` is an array of [VK\_MAX\_DRIVER\_INFO\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_INFO_SIZE.html) `char` containing a null-terminated UTF-8 string with additional information about the driver.
- `conformanceVersion` is the latest version of the Vulkan conformance test that the implementor has successfully tested this driver against prior to release (see [VkConformanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkConformanceVersion.html)).

If the `VkPhysicalDeviceDriverProperties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These are properties of the driver corresponding to a physical device.

`driverID` **must** be immutable for a given driver across instances, processes, driver versions, and system reboots.

## See Also

[VK\_KHR\_driver\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_driver_properties.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkConformanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkConformanceVersion.html), [VkDriverId](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverId.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
