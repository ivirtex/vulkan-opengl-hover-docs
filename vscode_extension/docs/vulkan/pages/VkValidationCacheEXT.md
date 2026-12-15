[**VkValidationCacheEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html) — Opaque handle to a validation cache object

Validation cache objects allow the result of internal validation to be reused, both within a single application run and between multiple runs. Reuse within a single run is achieved by passing the same validation cache object when creating supported Vulkan objects. Reuse across runs of an application is achieved by retrieving validation cache contents in one run of an application, saving the contents, and using them to preinitialize a validation cache on a subsequent run. The contents of the validation cache objects are managed by the validation layers. Applications **can** manage the host memory consumed by a validation cache object and control the amount of data retrieved from a validation cache object.

Validation cache objects are represented by `VkValidationCacheEXT` handles:

```c
// Provided by VK_EXT_validation_cache
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkValidationCacheEXT)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_EXT\_validation\_cache](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_cache.html), [VkShaderModuleValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html), [vkCreateValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateValidationCacheEXT.html), [vkDestroyValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyValidationCacheEXT.html), [vkGetValidationCacheDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetValidationCacheDataEXT.html), [vkMergeValidationCachesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkMergeValidationCachesEXT.html)
