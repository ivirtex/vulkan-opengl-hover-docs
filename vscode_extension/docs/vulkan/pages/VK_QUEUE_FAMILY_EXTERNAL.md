[**VK_QUEUE_FAMILY_EXTERNAL**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL.html) — External queue family index sentinel

The special queue family index [VK\_QUEUE\_FAMILY\_EXTERNAL](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL.html) represents any queue external to the resource’s current Vulkan instance, as long as the queue uses the same underlying device group or physical device, and the same driver version as the resource’s [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), as indicated by [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)::`deviceUUID` and [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)::`driverUUID`.

```c
#define VK_QUEUE_FAMILY_EXTERNAL (~1U)
```

```c
#define VK_QUEUE_FAMILY_EXTERNAL_KHR VK_QUEUE_FAMILY_EXTERNAL
```

## See Also

[VK\_KHR\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html)
