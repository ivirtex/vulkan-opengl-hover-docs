[**VkPhysicalDeviceLayeredApiPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiPropertiesKHR.html) — Structure describing a single layered implementation underneath the Vulkan physical device

The `VkPhysicalDeviceLayeredApiPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance7
typedef struct VkPhysicalDeviceLayeredApiPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t vendorID;
    uint32_t deviceID;
    VkPhysicalDeviceLayeredApiKHR layeredAPI;
    char deviceName[VK_MAX_PHYSICAL_DEVICE_NAME_SIZE];
} VkPhysicalDeviceLayeredApiPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vendorID` is a unique identifier for the vendor of the layered implementation.
- `deviceID` is a unique identifier for the layered implementation among devices available from the vendor.
- `layeredAPI` is a [VkPhysicalDeviceLayeredApiKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) specifying the API implemented by the layered implementation.
- `deviceName` is an array of [VK\_MAX\_PHYSICAL\_DEVICE\_NAME\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_PHYSICAL_DEVICE_NAME_SIZE.html) `char` containing a null-terminated UTF-8 string which is the name of the device.

## Description

If `layeredAPI` is [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_VULKAN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html), additional Vulkan-specific information can be queried by including the [VkPhysicalDeviceLayeredApiVulkanPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiVulkanPropertiesKHR.html) structure in the `pNext` chain. Otherwise if such a structure is included in the `pNext` chain, it is ignored.

## See Also

[VK\_KHR\_maintenance7](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance7.html), [VkPhysicalDeviceLayeredApiKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html), [VkPhysicalDeviceLayeredApiPropertiesListKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiPropertiesListKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
