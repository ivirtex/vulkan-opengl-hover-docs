[**VkShaderModuleValidationCacheCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html) — Specify validation cache to use during shader module creation

To use a [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html) to cache shader validation results, add a [VkShaderModuleValidationCacheCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleValidationCacheCreateInfoEXT.html) structure to the `pNext` chain of the [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure, specifying the cache object to use.

The `VkShaderModuleValidationCacheCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_validation_cache
typedef struct VkShaderModuleValidationCacheCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkValidationCacheEXT validationCache;
} VkShaderModuleValidationCacheCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `validationCache` is the validation cache object from which the results of prior validation attempts will be written, and to which new validation results for this [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) will be written (if not already present). The implementation **must** not access this object outside of the duration of the command this structure is passed to.

## See Also

[VK\_EXT\_validation\_cache](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_cache.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html)
