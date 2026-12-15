[**VkPhysicalDeviceLayeredApiKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) — API implemented by the layered implementation

The list of possible API implementations of a layered implementation underneath the Vulkan physical device, as returned in [VkPhysicalDeviceLayeredApiPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiPropertiesKHR.html)::`layeredAPI`, are:

```c
// Provided by VK_KHR_maintenance7
typedef enum VkPhysicalDeviceLayeredApiKHR {
    VK_PHYSICAL_DEVICE_LAYERED_API_VULKAN_KHR = 0,
    VK_PHYSICAL_DEVICE_LAYERED_API_D3D12_KHR = 1,
    VK_PHYSICAL_DEVICE_LAYERED_API_METAL_KHR = 2,
    VK_PHYSICAL_DEVICE_LAYERED_API_OPENGL_KHR = 3,
    VK_PHYSICAL_DEVICE_LAYERED_API_OPENGLES_KHR = 4,
} VkPhysicalDeviceLayeredApiKHR;
```

## Description

- [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_VULKAN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) - the device implements the Vulkan API.
- [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_D3D12\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) - the device implements the D3D12 API.
- [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_METAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) - the device implements the Metal API.
- [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_OPENGL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) - the device implements the OpenGL API.
- [VK\_PHYSICAL\_DEVICE\_LAYERED\_API\_OPENGLES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiKHR.html) - the device implements the OpenGL ES API.

## See Also

[VK\_KHR\_maintenance7](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance7.html), [VkPhysicalDeviceLayeredApiPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredApiPropertiesKHR.html)
