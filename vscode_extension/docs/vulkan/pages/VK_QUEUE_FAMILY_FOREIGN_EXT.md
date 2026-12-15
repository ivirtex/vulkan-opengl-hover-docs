[**VK_QUEUE_FAMILY_FOREIGN_EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) — Foreign queue family index sentinel

The special queue family index [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) represents any queue external to the resource’s current Vulkan instance, regardless of the queue’s underlying physical device or driver version. This includes, for example, queues for fixed-function image processing devices, media codec devices, and display devices, as well as all queues that use the same underlying device group or physical device, and the same driver version as the resource’s [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

```c
#define VK_QUEUE_FAMILY_FOREIGN_EXT (~2U)
```

## See Also

[VK\_EXT\_queue\_family\_foreign](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_queue_family_foreign.html)
