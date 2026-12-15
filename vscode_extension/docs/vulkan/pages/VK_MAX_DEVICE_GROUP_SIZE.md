[**VK_MAX_DEVICE_GROUP_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DEVICE_GROUP_SIZE.html) — Length of a physical device handle array

[VK\_MAX\_DEVICE\_GROUP\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DEVICE_GROUP_SIZE.html) is the length of an array containing [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) handle values representing all physical devices in a group, as returned in [VkPhysicalDeviceGroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGroupProperties.html)::`physicalDevices`.

```c
#define VK_MAX_DEVICE_GROUP_SIZE 32U
```

```c
#define VK_MAX_DEVICE_GROUP_SIZE_KHR VK_MAX_DEVICE_GROUP_SIZE
```

## See Also

[VK\_KHR\_device\_group\_creation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group_creation.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html)
