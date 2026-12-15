[**VK_MAX_GLOBAL_PRIORITY_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_GLOBAL_PRIORITY_SIZE.html) — Length of an array of global queue priorities

[VK\_MAX\_GLOBAL\_PRIORITY\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_GLOBAL_PRIORITY_SIZE.html) is the length of an array of [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html) enumerants representing supported queue priorities, as returned in [VkQueueFamilyGlobalPriorityProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityProperties.html)::`priorities`.

```c
#define VK_MAX_GLOBAL_PRIORITY_SIZE 16U
```

```c
#define VK_MAX_GLOBAL_PRIORITY_SIZE_KHR VK_MAX_GLOBAL_PRIORITY_SIZE
```

```c
#define VK_MAX_GLOBAL_PRIORITY_SIZE_EXT VK_MAX_GLOBAL_PRIORITY_SIZE
```

## See Also

[VK\_EXT\_global\_priority\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_global_priority_query.html), [VK\_KHR\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html)
