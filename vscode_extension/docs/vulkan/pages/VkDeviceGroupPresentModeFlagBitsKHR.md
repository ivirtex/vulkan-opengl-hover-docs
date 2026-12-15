[**VkDeviceGroupPresentModeFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html) — Bitmask specifying supported device group present modes

Bits which **may** be set in [VkDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentCapabilitiesKHR.html)::`modes`, indicating which device group presentation modes are supported, are:

```c
// Provided by VK_VERSION_1_1 with VK_KHR_swapchain, VK_KHR_device_group with VK_KHR_surface
typedef enum VkDeviceGroupPresentModeFlagBitsKHR {
    VK_DEVICE_GROUP_PRESENT_MODE_LOCAL_BIT_KHR = 0x00000001,
    VK_DEVICE_GROUP_PRESENT_MODE_REMOTE_BIT_KHR = 0x00000002,
    VK_DEVICE_GROUP_PRESENT_MODE_SUM_BIT_KHR = 0x00000004,
    VK_DEVICE_GROUP_PRESENT_MODE_LOCAL_MULTI_DEVICE_BIT_KHR = 0x00000008,
} VkDeviceGroupPresentModeFlagBitsKHR;
```

## Description

- [VK\_DEVICE\_GROUP\_PRESENT\_MODE\_LOCAL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html) specifies that any physical device with a presentation engine **can** present its own swapchain images.
- [VK\_DEVICE\_GROUP\_PRESENT\_MODE\_REMOTE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html) specifies that any physical device with a presentation engine **can** present swapchain images from any physical device in its `presentMask`.
- [VK\_DEVICE\_GROUP\_PRESENT\_MODE\_SUM\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html) specifies that any physical device with a presentation engine **can** present the sum of swapchain images from any physical devices in its `presentMask`.
- [VK\_DEVICE\_GROUP\_PRESENT\_MODE\_LOCAL\_MULTI\_DEVICE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html) specifies that multiple physical devices with a presentation engine **can** each present their own swapchain images.

## See Also

[VK\_KHR\_device\_group](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html), [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html), [VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDeviceGroupPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentInfoKHR.html), [VkDeviceGroupPresentModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagsKHR.html)
