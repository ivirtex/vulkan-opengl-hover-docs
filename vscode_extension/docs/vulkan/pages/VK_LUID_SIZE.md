[**VK_LUID_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUID_SIZE.html) — Length of a locally unique device identifier

[VK\_LUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUID_SIZE.html) is the length in `uint8_t` values of an array containing a locally unique device identifier, as returned in [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)::`deviceLUID`.

```c
#define VK_LUID_SIZE 8U
```

```c
#define VK_LUID_SIZE_KHR VK_LUID_SIZE
```

## See Also

[VK\_KHR\_external\_fence\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_capabilities.html), [VK\_KHR\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_capabilities.html), [VK\_KHR\_external\_semaphore\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_capabilities.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html)
